package web

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

const (
	wsWriteTimeout = 5 * time.Second
	recheckRights  = 5 * time.Second // of ordinary users while they are connected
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

// cameraLive sends live video over a WebSocket: a JSON message with the codecs,
// then the init segment and media packets as binary messages.
func (s *Server) cameraLive(w http.ResponseWriter, r *http.Request) {
	worker, err := s.mgr.Worker(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already replied
	}
	defer conn.Close()

	// A hijacked request is not cancelled when the client leaves, so watch the
	// socket to release the camera stream right away.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() {
		defer cancel()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	st := worker.Status()
	a := from(r)
	if !a.admin() || a.user.ID != "" {
		go func() {
			ticker := time.NewTicker(recheckRights)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if !s.access(r).allows(st.ID, config.LevelLive) {
						cancel()
						conn.Close() // also ends a write or a read that is waiting
						return
					}
				}
			}
		}()
	}

	direct := st.Stream
	if r.URL.Query().Get("quality") == "sd" && st.DetectStream != "" {
		direct = st.DetectStream
	}

	// Full quality is already flowing for recording and is shared from memory.
	// Everything else is proxied from go2rtc.
	if direct == st.Stream {
		if sub, unsubscribe, err := worker.SubscribeLive(); err == nil {
			defer unsubscribe()
			pump(conn, liveSource{codecs: sub.Codecs, init: sub.Init, next: func() ([]byte, error) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case pkt, open := <-sub.C:
					if !open {
						return nil, io.EOF
					}
					return pkt, nil
				}
			}})
			return
		}
	}
	srv, err := s.cfg.Server(st.ServerID)
	if err == nil {
		err = s.proxyLive(ctx, conn, srv, direct)
	}
	if err != nil && ctx.Err() == nil {
		sendJSON(conn, "error", a.explain(err).Error())
	}
}

// proxyLive reports only errors that happen before the first packet.
func (s *Server) proxyLive(ctx context.Context, conn *websocket.Conn, srv config.Server, stream string) error {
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

func pump(conn *websocket.Conn, src liveSource) {
	if sendJSON(conn, "mime", src.codecs) != nil || sendBinary(conn, src.init) != nil {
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
		if sendBinary(conn, pkt) != nil {
			return
		}
	}
}

func sendJSON(conn *websocket.Conn, kind, value string) error {
	_ = conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
	return conn.WriteJSON(map[string]string{"type": kind, "value": value})
}

func sendBinary(conn *websocket.Conn, data []byte) error {
	_ = conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
	return conn.WriteMessage(websocket.BinaryMessage, data)
}
