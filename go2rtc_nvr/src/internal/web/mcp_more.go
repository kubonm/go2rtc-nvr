package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/render"
	"go2rtc-nvr/internal/vision"
)

// Tools beside the basic ones in mcp.go. Two of them do more than reading what is
// there anyway, and an administrator can turn each off: pictures from inside of clips
// and correcting of marks.
const (
	mcpFrames     = 6 // pictures of a clip at once
	mcpFrameWidth = 960
	mcpFrameTime  = 20 * time.Second
	mcpLines      = 100 // of the log, unless more are wanted
	mcpLinesMost  = 400
	mcpCorrects   = 30 // a day, so that a confused assistant does not spoil much
	pageErrors    = 40 // that are kept, in memory only
)

var mcpKinds = []string{vision.Person, vision.Animal, vision.Vehicle}

var moreTools = []mcpTool{
	{
		Name: "clip_frames", Title: "Pictures from inside of a clip",
		Description: "Pictures of one clip at chosen seconds from its beginning, and with \"recognize\" also what the model sees in each of them. Shows whether somebody was in the clip although the thumbnail is empty or blurred. An administrator can turn this off.",
		InputSchema: object([]string{"id", "seconds"}, map[string]any{
			"id":        map[string]any{"type": "string", "description": "from list_clips"},
			"seconds":   map[string]any{"type": "array", "items": map[string]any{"type": "number", "minimum": 0}, "minItems": 1, "maxItems": mcpFrames},
			"recognize": map[string]any{"type": "boolean", "description": "about 0.2 s of a processor core for each picture"},
		}), run: mcpInside,
	},
	{
		Name: "storage", Title: "Storage",
		Description: "How much each camera takes and records a day, the quota, for how many days there is room, the space of exports and of the bin.",
		InputSchema: object(nil, map[string]any{}), run: func(s *Server, _ json.RawMessage) ([]mcpContent, error) { return textOf(s.usage()) },
	},
	{
		Name: "exports", Title: "Exports",
		Description: "Finished videos and GIFs with their size, and those that are being made or have failed, with the error. Titles that users have written and who made them are left out.",
		InputSchema: object(nil, map[string]any{}), run: mcpExports,
	},
	{
		Name: "false_alarms", Title: "Settings of motion",
		Description: "What can be learned about a camera from clips marked as false alarms: how many there are, and which setting would avoid them and how many other clips would be lost by it.",
		InputSchema: object([]string{"camera_id"}, map[string]any{"camera_id": map[string]any{"type": "string", "description": "see nvr_state"}}), run: mcpTuning,
	},
	{
		Name: "log", Title: "Log of the NVR",
		Description: "The last lines of the log since the start, the oldest first, without addresses and names of users.",
		InputSchema: object(nil, map[string]any{
			"lines":    map[string]any{"type": "integer", "minimum": 1, "maximum": mcpLinesMost, "description": fmt.Sprintf("%d by default", mcpLines)},
			"contains": map[string]any{"type": "string", "description": "only lines with this text, such as [export] or the id of a camera"},
		}), run: mcpLog,
	},
	{
		Name: "page_errors", Title: "Errors of the page",
		Description: "Errors of the program in browsers since access was allowed and the NVR started, the latest first: the message, where it happened, the open view, the browser and the size of its window. A repeated one is counted.",
		InputSchema: object(nil, map[string]any{}), run: mcpPageErrors,
	},
	{
		Name: "learning", Title: "What was learned",
		Description: "For each camera how many clips are marked with what, how many of these marks were wrong, and every learned mistake: who has corrected it (user, assistant or the NVR itself), what the thing is instead and in how many pictures it was seen again. Also marked and wrong clips for each of the last 14 days.",
		InputSchema: object(nil, map[string]any{}), run: func(s *Server, _ json.RawMessage) ([]mcpContent, error) { return textOf(s.learned()) },
	},
	{
		Name: "correct_mark", Title: "Take a wrong mark away",
		Description: "Says that clips of one camera do not show a person, an animal or a vehicle although they are marked so. The mark is taken from them and from clips in which the same thing stands in the same place, and the NVR does not mark it there again. " +
			fmt.Sprintf("Look at the clips first with clip_pictures, and do this only when the user wants it. Returns the id for undo_correction. At most %d a day. An administrator can turn this off.", mcpCorrects),
		InputSchema: object([]string{"ids", "kind"}, map[string]any{
			"ids": idList(mcpPictures), "kind": map[string]any{"type": "string", "enum": mcpKinds, "description": "the wrong one"},
			"is":   map[string]any{"type": "string", "enum": mcpKinds, "description": "what the marked thing is instead, such as an animal that was taken for a person. The clip gets this mark, and so will others that show the same. Also possible for one clip that has lost the kind already"},
			"keep": map[string]any{"type": "boolean", "description": "the clip does show the kind, but elsewhere: it stays marked, and only the marked thing is learned. Look inside with clip_frames to know that. Not together with \"is\""},
		}), changes: true, run: mcpCorrect,
	},
	{
		Name: "add_mark", Title: "Add a mark that is missing",
		Description: "Marks clips with a person, an animal or a vehicle that the NVR has missed. Look inside with clip_frames first, and do this only when the user wants it. " +
			fmt.Sprintf("Counts to the same %d a day as correct_mark. An administrator can turn this off.", mcpCorrects),
		InputSchema: object([]string{"ids", "kind"}, map[string]any{
			"ids": idList(mcpPictures), "kind": map[string]any{"type": "string", "enum": mcpKinds},
			"remove": map[string]any{"type": "boolean", "description": "takes back a mark that was added, not one of the NVR"},
		}), changes: true, run: mcpAddMark,
	},
	{
		Name: "undo_correction", Title: "Take a correction back",
		Description: "Gives the clips back what correct_mark took from them. Works only for corrections made with that tool, see learning.",
		InputSchema: object([]string{"correction"}, map[string]any{"correction": map[string]any{"type": "string", "description": "id from correct_mark"}}), changes: true, run: mcpUncorrect,
	},
}

func init() {
	mcpTools = append(mcpTools, moreTools...)
	for i := range mcpTools {
		mcpTools[i].Annotations = map[string]any{"readOnlyHint": !mcpTools[i].changes, "destructiveHint": false, "openWorldHint": false}
	}
}

var (
	errFramesOff  = errors.New("an administrator has turned pictures from inside of clips off, in Settings → Access for debugging")
	errCorrectOff = errors.New("an administrator has turned correcting of marks off, in Settings → Access for debugging")
	errCorrects   = fmt.Errorf("there were %d corrections in 24 hours already, more have to be made in the app", mcpCorrects)
)

// extracting is for one at a time: each needs a processor core for a moment.
var extracting sync.Mutex

func mcpInside(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		ID        string    `json:"id"`
		Seconds   []float64 `json:"seconds"`
		Recognize bool      `json:"recognize"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	if !s.cfg.Snapshot().Debug.Frames {
		return nil, errFramesOff
	}
	if len(in.Seconds) == 0 || len(in.Seconds) > mcpFrames {
		return nil, fmt.Errorf("seconds: 1 to %d of them are possible at once", mcpFrames)
	}
	path, rec, found := s.store.VideoPath(in.ID)
	if !found {
		return nil, fmt.Errorf("the clip %q does not exist", in.ID)
	}
	extracting.Lock()
	defer extracting.Unlock()
	if in.Recognize {
		defer s.mgr.Rest()
	}
	ctx, cancel := context.WithTimeout(context.Background(), mcpFrameTime)
	defer cancel()
	var out []mcpContent
	for _, second := range in.Seconds {
		about := map[string]any{"second": second, "time": rec.StartTime.Add(time.Duration(second * float64(time.Second)))}
		picture, err := render.Frame(ctx, path, second, mcpFrameWidth)
		if err != nil {
			about["error"] = err.Error()
		} else if in.Recognize {
			if about["sees"], err = s.mgr.LookAgain(picture); err != nil {
				return nil, err
			}
		}
		text, _ := textOf(about)
		if out = append(out, text...); picture != nil {
			out = append(out, mcpContent{Type: "image", Data: picture, MimeType: "image/jpeg"})
		}
	}
	return out, nil
}

func mcpExports(s *Server, _ json.RawMessage) ([]mcpContent, error) {
	clean := s.cleaner()
	files := s.exports.List()
	for i := range files {
		files[i].Owner = ""
		if files[i].Renamed {
			files[i].Title = ""
		}
	}
	jobs := s.exports.Jobs()
	for i := range jobs {
		jobs[i].Error = clean(jobs[i].Error)
	}
	return textOf(map[string]any{"exports": files, "jobs": jobs, "ffmpeg": render.Program() != "", "threads": render.Threads()})
}

func mcpTuning(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		Camera string `json:"camera_id"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	tuning, err := s.mgr.Tuning(in.Camera)
	if err != nil {
		return nil, err
	}
	return textOf(tuning)
}

func mcpLog(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	in := struct {
		Lines    int    `json:"lines"`
		Contains string `json:"contains"`
	}{Lines: mcpLines}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	if in.Lines < 1 || in.Lines > mcpLinesMost {
		return nil, fmt.Errorf("lines can be 1 to %d", mcpLinesMost)
	}
	lines := []string{}
	if s.log != nil {
		lines = s.log.Last(in.Lines, in.Contains)
	}
	clean, snap := s.cleaner(), s.cfg.Snapshot()
	hide := []string{}
	if snap.DataDir != "" {
		hide = append(hide, snap.DataDir, "<data>")
	}
	for _, u := range snap.Users {
		if len(u.Name) > 2 {
			hide = append(hide, u.Name, "<user>")
		}
	}
	private := strings.NewReplacer(hide...)
	for i := range lines {
		lines[i] = clean(private.Replace(lines[i]))
	}
	return textOf(lines)
}

// --- Errors of the page ---

type pageError struct {
	Time    time.Time `json:"time"`
	Count   int       `json:"count"`
	Text    string    `json:"text"`
	Where   string    `json:"where"`
	View    string    `json:"view"`
	Browser string    `json:"browser"`
	Window  string    `json:"window"`
}

type pageErrorList struct {
	mu   sync.Mutex
	list []pageError
}

func (s *Server) reportPageError(w http.ResponseWriter, r *http.Request) error {
	var in pageError
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.Text == "" || len(in.Text) > 500 || len(in.Where) > 2000 || len(in.View) > 20 || len(in.Browser) > 40 || len(in.Window) > 20 {
		return config.ErrInvalid
	}
	if !s.debugging() {
		return ok(w, map[string]any{"ok": true})
	}
	in.Time, in.Count = time.Now(), 1
	p := &s.pageErrors
	p.mu.Lock()
	defer p.mu.Unlock()
	if i := slices.IndexFunc(p.list, func(e pageError) bool { return e.Text == in.Text && e.Where == in.Where && e.Browser == in.Browser }); i >= 0 {
		in.Count += p.list[i].Count
		p.list = slices.Delete(p.list, i, i+1)
	}
	p.list = append(p.list, in)
	if n := len(p.list) - pageErrors; n > 0 {
		p.list = slices.Delete(p.list, 0, n)
	}
	return ok(w, map[string]any{"ok": true})
}

func mcpPageErrors(s *Server, _ json.RawMessage) ([]mcpContent, error) {
	s.pageErrors.mu.Lock()
	list := append([]pageError{}, s.pageErrors.list...)
	s.pageErrors.mu.Unlock()
	slices.Reverse(list)
	clean := s.cleaner()
	for i := range list {
		list[i].Text, list[i].Where = clean(list[i].Text), clean(list[i].Where)
	}
	return textOf(list)
}

// --- Corrections ---

// taught are the times of the corrections made through the access.
type taught struct {
	mu   sync.Mutex
	when []time.Time
}

func (s *Server) assistant() string { return s.cfg.Snapshot().Debug.Address + " (MCP)" }

func mcpCorrect(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		IDs  []string `json:"ids"`
		Kind string   `json:"kind"`
		Is   string   `json:"is"`
		Keep bool     `json:"keep"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	if !s.cfg.Snapshot().Debug.Correct {
		return nil, errCorrectOff
	}
	if len(in.IDs) == 0 || len(in.IDs) > mcpPictures || in.Kind == "" {
		return nil, fmt.Errorf("a kind and 1 to %d ids are needed", mcpPictures)
	}
	var id string
	changed, err := s.marking(in.IDs[0], "mark", func() (n int, err error) {
		n, id, err = s.mgr.Correct(nvr.Correction{IDs: in.IDs, Kind: in.Kind, Is: in.Is, Keep: in.Keep, By: nvr.ByAssistant})
		return n, err
	})
	if err != nil {
		return nil, err
	}
	return textOf(map[string]any{"correction": id, "changed_clips": changed})
}

// marking lets the assistant change marks as often as it may in a day, and notes that
// in the history of the camera of a clip.
func (s *Server) marking(clip, did string, change func() (int, error)) (changed int, err error) {
	t := &s.taught
	t.mu.Lock()
	defer t.mu.Unlock()
	t.when = slices.DeleteFunc(t.when, func(at time.Time) bool { return time.Since(at) > 24*time.Hour })
	if len(t.when) >= mcpCorrects {
		return 0, errCorrects
	}
	_, rec, _ := s.store.VideoPath(clip)
	if changed, err = change(); err != nil {
		return 0, err
	}
	t.when = append(t.when, time.Now())
	s.mgr.Changed(s.assistant(), did, rec.CameraName)
	s.mgr.Publish(nvr.Event{Type: nvr.EventRecordingSaved}) // to load them again
	return changed, nil
}

func mcpAddMark(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		IDs    []string `json:"ids"`
		Kind   string   `json:"kind"`
		Remove bool     `json:"remove"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	if !s.cfg.Snapshot().Debug.Correct {
		return nil, errCorrectOff
	}
	if len(in.IDs) == 0 || len(in.IDs) > mcpPictures {
		return nil, fmt.Errorf("1 to %d ids are needed", mcpPictures)
	}
	did := "mark_added"
	if in.Remove {
		did = "mark_back"
	}
	changed, err := s.marking(in.IDs[0], did, func() (int, error) { return s.mgr.Add(in.IDs, in.Kind, !in.Remove) })
	if err != nil {
		return nil, err
	}
	return textOf(map[string]any{"changed_clips": changed})
}

func mcpUncorrect(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		Correction string `json:"correction"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	if !s.cfg.Snapshot().Debug.Correct {
		return nil, errCorrectOff
	}
	cam, by, _ := s.mgr.LessonCamera(in.Correction)
	if by != nvr.ByAssistant { // also "", which would take back all of them
		return nil, fmt.Errorf("the correction %q was not made here", in.Correction)
	}
	s.mgr.Uncorrect(in.Correction)
	name := cam
	for _, st := range s.mgr.Statuses() {
		if st.ID == cam {
			name = st.Name
		}
	}
	s.mgr.Changed(s.assistant(), "mark_back", name)
	s.mgr.Publish(nvr.Event{Type: nvr.EventRecordingSaved})
	return textOf(map[string]any{"ok": true})
}
