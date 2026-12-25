package go2rtc

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"go2rtc-nvr/internal/config"
)

const maxSignal = 256 << 10

// Message is what go2rtc exchanges over its WebSocket.
type Message struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Signaling opens the WebSocket over which a browser and go2rtc agree on a
// WebRTC connection. The video itself then flows between the two of them.
func (c *Client) Signaling(ctx context.Context, srv config.Server, stream string) (*websocket.Conn, error) {
	rest, ok := strings.CutPrefix(srv.URL, "http") // http becomes ws, https becomes wss
	if !ok {
		return nil, errors.New("invalid server URL")
	}
	header := http.Header{"User-Agent": {userAgent}}
	if srv.Username != "" || srv.Password != "" {
		header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(srv.Username+":"+srv.Password)))
	}
	dialer := websocket.Dialer{Proxy: http.ProxyFromEnvironment, HandshakeTimeout: apiTimeout}
	if srv.InsecureTLS {
		dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // opt-in per server
	}
	ctx, cancel := context.WithTimeout(ctx, apiTimeout+time.Second)
	defer cancel()
	conn, resp, err := dialer.DialContext(ctx, "ws"+rest+"/api/ws?"+url.Values{"src": {stream}}.Encode(), header)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(maxSignal)
	return conn, nil
}
