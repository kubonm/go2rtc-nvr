package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
)

const (
	wsWriteTimeout = 5 * time.Second
	recheckRights  = 5 * time.Second // of ordinary users while they are connected
	maxSignal      = 64 << 10        // of one message from the page
)

var upgrader = websocket.Upgrader{
	// rejectCrossSite has already checked the origin.
	CheckOrigin: func(*http.Request) bool { return true },
}

// liveSource yields ready-to-append fMP4 packets of one live stream.
type liveSource struct {
	codecs string
	init   []byte
	next   func() ([]byte, error)
}

// liveConn is the WebSocket of a viewer, written to by several goroutines.
type liveConn struct {
	*websocket.Conn
	mu sync.Mutex
}

// cameraLive sends live video over a WebSocket: a JSON message with the codecs,
// then the init segment and media packets as binary messages.
//
// Meanwhile the page may offer a direct WebRTC connection to go2rtc, whose
// messages are passed on. Once it works, the page sends "stop" and gets no more
// media. The socket stays open: when it closes, the page ends the video, too.
func (s *Server) cameraLive(w http.ResponseWriter, r *http.Request) {
	worker, err := s.mgr.Worker(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already replied
	}
	conn := &liveConn{Conn: ws}
	defer conn.Close()
	conn.SetReadLimit(maxSignal)

	st := worker.Status()
	direct := st.Stream
	if r.URL.Query().Get("quality") == "sd" && st.DetectStream != "" {
		direct = st.DetectStream
	}
	srv, srvErr := s.cfg.Server(st.ServerID)

	// A hijacked request is not cancelled when the client leaves, so watch the
	// socket to release the camera stream right away.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	media, stopMedia := context.WithCancel(ctx)
	defer stopMedia()
	go func() {
		defer cancel()
		var offers chan go2rtc.Message
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var msg go2rtc.Message
			if json.Unmarshal(raw, &msg) != nil {
				continue
			}
			switch {
			case msg.Type == "stop":
				stopMedia()
			case msg.Type == "webrtc/offer" && offers == nil && srvErr == nil:
				offers = make(chan go2rtc.Message, 32)
				offers <- msg
				go s.signal(ctx, conn, srv, direct, offers)
			case msg.Type == "webrtc/candidate" && offers != nil:
				select {
				case offers <- msg:
				default: // nobody has that many addresses
				}
			}
		}
	}()

	a := from(r)
	go s.watchRights(ctx, r, st.ID, config.LevelLive, func() {
		cancel()
		conn.Close() // also ends a write or a read that is waiting
	})

	err = srvErr
	var sub *nvr.LiveSub
	var unsubscribe func()
	if direct == st.Stream {
		sub, unsubscribe, _ = worker.SubscribeLive()
	}
	if sub != nil {
		// Full quality is already flowing for recording and is shared from memory.
		pump(conn, liveSource{codecs: sub.Codecs, init: sub.Init, next: func() ([]byte, error) {
			select {
			case <-media.Done():
				return nil, media.Err()
			case pkt, open := <-sub.C:
				if !open {
					return nil, io.EOF
				}
				return pkt, nil
			}
		}})
		unsubscribe()
		err = nil
	} else if err == nil { // everything else is proxied from go2rtc
		err = s.proxyLive(media, conn, srv, direct)
	}
	if media.Err() != nil {
		conn.keepOpen(ctx)
	} else if err != nil {
		_ = conn.sendJSON("error", a.explain(err).Error())
	}
}

// watchRights calls stop when the user loses the rights for the camera.
func (s *Server) watchRights(ctx context.Context, r *http.Request, cameraID string, need config.Level, stop func()) {
	if a := from(r); a.admin() && a.user.ID == "" {
		return // nobody else has access here
	}
	ticker := time.NewTicker(recheckRights)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !s.access(r).allows(cameraID, need) {
				stop()
				return
			}
		}
	}
}

// cameraTalk helps the page to connect its microphone to the speaker of a camera.
// The sound flows straight from the browser to go2rtc.
func (s *Server) cameraTalk(w http.ResponseWriter, r *http.Request) {
	worker, err := s.mgr.Worker(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	st, stream := worker.Status(), worker.TalkStream()
	srv, err := s.cfg.Server(st.ServerID)
	if stream == "" || err != nil {
		http.Error(w, "the camera has no speaker", http.StatusNotFound)
		return
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already replied
	}
	conn := &liveConn{Conn: ws}
	defer conn.Close()
	conn.SetReadLimit(maxSignal)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	offers := make(chan go2rtc.Message, 32)
	go s.signal(ctx, conn, srv, stream, offers)
	go s.watchRights(ctx, r, st.ID, config.LevelControl, func() { conn.Close() })
	go conn.keepOpen(ctx)
	for {
		var msg go2rtc.Message
		if conn.ReadJSON(&msg) != nil {
			return
		}
		if msg.Type == "webrtc/offer" || msg.Type == "webrtc/candidate" {
			select {
			case offers <- msg:
			default:
			}
		}
	}
}

// signal passes WebRTC messages between a viewer and go2rtc. The stream is
// chosen here, so the page cannot ask for another one.
func (s *Server) signal(ctx context.Context, conn *liveConn, srv config.Server, stream string, offers <-chan go2rtc.Message) {
	up, err := s.client.Signaling(ctx, srv, stream)
	if err != nil {
		_ = conn.sendJSON("webrtc/error", "")
		return
	}
	stop := context.AfterFunc(ctx, func() { up.Close() })
	defer stop()
	defer up.Close()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-offers:
				_ = up.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
				if up.WriteJSON(msg) != nil {
					return
				}
			}
		}
	}()
	for {
		var msg struct {
			Type  string `json:"type"`
			Value any    `json:"value"`
		}
		if up.ReadJSON(&msg) != nil {
			return // a connection that works does not need it any more
		}
		value, _ := msg.Value.(string)
		switch msg.Type {
		case "webrtc/answer", "webrtc/candidate":
			err = conn.sendJSON(msg.Type, value)
		case "error":
			err = conn.sendJSON("webrtc/error", "") // the text may contain addresses
		}
		if err != nil {
			return
		}
	}
}

// keepOpen waits until the viewer leaves. Proxies would close a silent socket.
func (c *liveConn) keepOpen(ctx context.Context) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if c.sendJSON("ping", "") != nil {
				return
			}
		}
	}
}

// proxyLive reports only errors that happen before the first packet.
func (s *Server) proxyLive(ctx context.Context, conn *liveConn, srv config.Server, stream string) error {
	ms, err := s.client.OpenStream(ctx, srv, stream)
	if err != nil {
		return err
	}
	defer ms.Close()
	var rebase fmp4.Rebaser
	pump(conn, liveSource{codecs: ms.Codecs, init: ms.Init.Raw, next: func() ([]byte, error) {
		for {
			frag, err := ms.Next()
			if err != nil {
				return nil, err
			}
			if pkt := rebase.Packet(frag); pkt != nil {
				return pkt, nil
			}
		}
	}})
	return nil
}

func pump(conn *liveConn, src liveSource) {
	if conn.sendJSON("mime", src.codecs) != nil || conn.sendBinary(src.init) != nil {
		return
	}
	for {
		pkt, err := src.next()
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				_ = conn.WriteControl(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseGoingAway, "stream ended"), time.Now().Add(time.Second))
			}
			return
		}
		if conn.sendBinary(pkt) != nil {
			return
		}
	}
}

func (c *liveConn) sendJSON(kind, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
	return c.WriteJSON(go2rtc.Message{Type: kind, Value: value})
}

func (c *liveConn) sendBinary(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
	return c.WriteMessage(websocket.BinaryMessage, data)
}
