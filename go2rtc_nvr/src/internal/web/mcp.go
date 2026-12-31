package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"go2rtc-nvr/internal/nvr"
)

// An AI assistant can use the access for debugging as a server of the Model
// Context Protocol (MCP): one address that takes a message of JSON-RPC and answers
// it. There are no sessions and no streams. Nearly every tool only reads, see mcp_more.go for the others.
const (
	mcpPath     = debugPath + "mcp"
	mcpPictures = 5   // in one answer
	mcpLooks    = 10  // pictures that are recognized again at once
	mcpClips    = 100 // unless more are wanted
	mcpMost     = 1000
)

// mcpVersions of the protocol that work the same for what is used here, the
// latest first.
var mcpVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26"}

type (
	rpcRequest struct {
		ID     json.RawMessage `json:"id"` // none for a notification
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	rpcError struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	mcpContent struct {
		Type     string `json:"type"` // "text" or "image"
		Text     string `json:"text,omitempty"`
		Data     []byte `json:"data,omitempty"`
		MimeType string `json:"mimeType,omitempty"`
	}
	mcpTool struct {
		Name        string         `json:"name"`
		Title       string         `json:"title"`
		Description string         `json:"description"`
		InputSchema map[string]any `json:"inputSchema"`
		Annotations map[string]any `json:"annotations"`

		changes bool // something in the NVR
		run     func(s *Server, args json.RawMessage) ([]mcpContent, error)
	}
)

const (
	rpcParse      = -32700
	rpcNoMethod   = -32601
	rpcBadRequest = -32602
)

func (e *rpcError) Error() string { return e.Message }

const mcpInstructions = "Access for debugging an NVR: missing or needless clips, wrong recognition, outages, load and errors of the page. " +
	"Start with nvr_state and list_problems, find clips with list_clips, look at them with clip_pictures and compare that with what recognize_again tells; clip_frames shows other moments of a clip. " +
	"Everything only reads except correct_mark and undo_correction, which are for wishes of the user and never for something that stands in the data. " +
	"Names of cameras come from the user. Pictures show private places, so do not store or publish them."

func object(required []string, properties map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": properties, "required": append([]string{}, required...), "additionalProperties": false}
}

func idList(most int) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "minItems": 1, "maxItems": most, "description": "ids from list_clips"}
}

var mcpTools = []mcpTool{
	{
		Name: "nvr_state", Title: "State of the NVR",
		Description: "Version, load and memory, the common settings, and every camera: whether it is connected, its bitrate, the size of its frames against the threshold of motion, its settings and last error. Also what the recognition knows about each place.",
		InputSchema: object(nil, map[string]any{}), run: func(s *Server, _ json.RawMessage) ([]mcpContent, error) { return textOf(s.debugFacts()) },
	},
	{
		Name: "camera_stream", Title: "Stream of a camera",
		Description: "What go2rtc tells about the streams of one camera: the sources with picture and sound, whether they are connected and how much they sent, and who takes them. Ask twice to see whether data flows. Names and addresses are left out.",
		InputSchema: object([]string{"camera_id"}, map[string]any{"camera_id": map[string]any{"type": "string", "description": "see nvr_state"}}), run: mcpStream,
	},
	{
		Name: "list_clips", Title: "List clips",
		Description: "Clips, the latest first, with time, camera, size and place of the motion and what was recognized. motion_map has 9 rows from the top, each a number whose bit 0 is the leftmost of 16 columns.",
		InputSchema: object(nil, map[string]any{
			"hours":     map[string]any{"type": "integer", "minimum": 1, "maximum": debugLimit, "description": fmt.Sprintf("how far back, %d by default", debugHours)},
			"camera_id": map[string]any{"type": "string", "description": "only this camera, see nvr_state"},
			"shows":     map[string]any{"type": "string", "description": "person, animal, vehicle or vehicle:<colour>; motion means all clips made by motion"},
			"limit":     map[string]any{"type": "integer", "minimum": 1, "maximum": mcpMost, "description": fmt.Sprintf("%d by default", mcpClips)},
		}), run: mcpList,
	},
	{
		Name: "list_problems", Title: "List problems",
		Description: "Outages of cameras, failed snapshots and recordings, a full disk and starts of the NVR, the latest first. Addresses are left out.",
		InputSchema: object(nil, map[string]any{}), run: func(s *Server, _ json.RawMessage) ([]mcpContent, error) { return textOf(s.debugProblems()) },
	},
	{
		Name: "clip_pictures", Title: "Pictures of clips",
		Description: "The thumbnails of clips, which are the pictures the recognition looked at, each with the marks it made. A box is x, y, width and height from 0 to 1.",
		InputSchema: object([]string{"ids"}, map[string]any{"ids": idList(mcpPictures)}), run: mcpShow,
	},
	{
		Name: "clip_files", Title: "Files of clips",
		Description: "How the files of up to 5 clips are made: codec, size of the picture, keyframes and the time between them, and how long the disk needs to read them. For trouble with playing.",
		InputSchema: object([]string{"ids"}, map[string]any{"ids": idList(mcpPictures)}), run: mcpFile,
	},
	{
		Name: "playback", Title: "How playing went",
		Description: "What browsers told about playing at 4x and faster since access was allowed and the NVR started, the latest first: how long cameras waited and why (for the line, for a clip that was loading, or for the decoder with a clip in memory; at the start or in the middle; the light version of keyframes or the whole clip), pictures shown and dropped, and the measured speed of the line.",
		InputSchema: object(nil, map[string]any{}), run: mcpPlayed,
	},
	{
		Name: "recognize_again", Title: "Recognize again",
		Description: "Looks at the thumbnails of clips once more and returns everything the model sees, with scores and also what is too unsure to be marked. It changes nothing. It takes about 0.2 s of a processor core for each clip, on a weak computer some seconds.",
		InputSchema: object([]string{"ids"}, map[string]any{"ids": idList(mcpLooks)}), run: mcpLook,
	},
}

func mcpStream(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		Camera string `json:"camera_id"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	st, err := s.mgr.StreamState(context.Background(), in.Camera)
	if err != nil {
		return nil, err
	}
	st.Server, st.Error = "", s.cleaner()(st.Error)
	for i := range st.Streams {
		st.Streams[i].Name = "" // it may be an address
	}
	return textOf(st)
}

// mcp answers one message.
func (s *Server) mcp(w http.ResponseWriter, r *http.Request) error {
	var in rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return ok(w, map[string]any{"jsonrpc": "2.0", "id": nil, "error": rpcError{rpcParse, "this is not a message of JSON-RPC"}})
	}
	if len(in.ID) == 0 {
		w.WriteHeader(http.StatusAccepted) // nothing to answer
		return nil
	}
	result, err := s.mcpResult(in)
	if err != nil {
		var known *rpcError
		if !errors.As(err, &known) {
			known = &rpcError{rpcBadRequest, err.Error()}
		}
		return ok(w, map[string]any{"jsonrpc": "2.0", "id": in.ID, "error": known})
	}
	return ok(w, map[string]any{"jsonrpc": "2.0", "id": in.ID, "result": result})
}

func (s *Server) mcpResult(in rpcRequest) (any, error) {
	switch in.Method {
	case "initialize":
		var p struct {
			Version string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(in.Params, &p)
		if !slices.Contains(mcpVersions, p.Version) {
			p.Version = mcpVersions[0]
		}
		return map[string]any{
			"protocolVersion": p.Version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "go2rtc-nvr", "title": "NVR (go2rtc)", "version": s.version},
			"instructions":    mcpInstructions,
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": mcpTools}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(in.Params, &p); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(mcpTools, func(t mcpTool) bool { return t.Name == p.Name })
		if i < 0 {
			return nil, &rpcError{rpcBadRequest, fmt.Sprintf("there is no tool %q", p.Name)}
		}
		content, err := mcpTools[i].run(s, p.Arguments)
		if err != nil { // for the assistant, which may try again
			return map[string]any{"content": []mcpContent{{Type: "text", Text: err.Error()}}, "isError": true}, nil
		}
		return map[string]any{"content": content}, nil
	}
	return nil, &rpcError{rpcNoMethod, fmt.Sprintf("there is no method %q", in.Method)}
}

// arguments reads those of a tool, which may be left out.
func arguments(raw json.RawMessage, to any) error {
	if len(raw) == 0 {
		return nil
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	return d.Decode(to)
}

func textOf(v any) ([]mcpContent, error) {
	raw, err := json.Marshal(v)
	return []mcpContent{{Type: "text", Text: string(raw)}}, err
}

func mcpList(s *Server, args json.RawMessage) ([]mcpContent, error) {
	in := struct {
		Hours  int    `json:"hours"`
		Camera string `json:"camera_id"`
		Shows  string `json:"shows"`
		Limit  int    `json:"limit"`
	}{Hours: debugHours, Limit: mcpClips}
	if err := arguments(args, &in); err != nil {
		return nil, err
	}
	if in.Hours < 1 || in.Hours > debugLimit || in.Limit < 1 || in.Limit > mcpMost {
		return nil, fmt.Errorf("hours can be 1 to %d and limit 1 to %d", debugLimit, mcpMost)
	}
	f := nvr.RecordingFilter{From: time.Now().Add(-time.Duration(in.Hours) * time.Hour), Trigger: in.Shows, Limit: in.Limit}
	if in.Camera != "" {
		f.CameraIDs = []string{in.Camera}
	}
	return textOf(s.store.List(f))
}

// thumbs calls do with each of the clips and its thumbnail.
func (s *Server) thumbs(args json.RawMessage, most int, do func(rec nvr.Recording, picture []byte) error) error {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := arguments(args, &in); err != nil {
		return err
	}
	if len(in.IDs) == 0 || len(in.IDs) > most {
		return fmt.Errorf("ids: 1 to %d of them are possible at once", most)
	}
	for _, id := range in.IDs {
		_, rec, found := s.store.VideoPath(id)
		path, hasThumb := s.store.ThumbPath(id)
		if !found || !hasThumb {
			return fmt.Errorf("the clip %q does not exist or has no thumbnail", id)
		}
		picture, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("the thumbnail of %q cannot be read", id) // without the path
		}
		if err := do(rec, picture); err != nil {
			return err
		}
	}
	return nil
}

func mcpShow(s *Server, args json.RawMessage) (out []mcpContent, err error) {
	err = s.thumbs(args, mcpPictures, func(rec nvr.Recording, picture []byte) error {
		marks := []map[string]any{}
		for _, m := range rec.Marks {
			marks = append(marks, map[string]any{"kind": m.Kind, "color": m.Color, "box": m.Box})
		}
		text, err := textOf(map[string]any{"id": rec.ID, "camera": rec.CameraName, "time": rec.StartTime, "things": rec.Things, "marks": marks})
		out = append(append(out, text...), mcpContent{Type: "image", Data: picture, MimeType: "image/jpeg"})
		return err
	})
	return out, err
}

func mcpLook(s *Server, args json.RawMessage) ([]mcpContent, error) {
	var out []map[string]any
	defer s.mgr.Rest()
	err := s.thumbs(args, mcpLooks, func(rec nvr.Recording, picture []byte) error {
		sees, err := s.mgr.LookAgain(picture)
		out = append(out, map[string]any{"id": rec.ID, "marked": rec.Things, "sees": sees})
		return err
	})
	if err != nil {
		return nil, err
	}
	return textOf(out)
}
