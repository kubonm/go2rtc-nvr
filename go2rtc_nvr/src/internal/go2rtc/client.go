// Package go2rtc is a small client for the go2rtc HTTP API.
package go2rtc

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

const (
	apiTimeout    = 8 * time.Second
	maxSnapshot   = 8 << 20
	defaultCodecs = `video/mp4; codecs="avc1.4D0028"`
)

// Stream watchdog: go2rtc may need a while to wake a camera, but once media
// flows a longer silence means a dead connection. Variables only for tests.
var (
	ConnectTimeout = 30 * time.Second
	StallTimeout   = 15 * time.Second
)

// ErrStalled reports a stream that stayed open but stopped delivering media.
var ErrStalled = errors.New("stream stalled")

// Client keeps one connection pool per TLS policy and is safe for concurrent use.
type Client struct {
	secure   *http.Client
	insecure *http.Client
}

func NewClient() *Client {
	return &Client{secure: newHTTPClient(false), insecure: newHTTPClient(true)}
}

func newHTTPClient(insecureTLS bool) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = 16
	if insecureTLS {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // opt-in per server
	}
	return &http.Client{Transport: tr}
}

// Info identifies a go2rtc instance.
type Info struct {
	Version string `json:"version"`
	Host    string `json:"host"`
}

func (c *Client) get(ctx context.Context, srv config.Server, path string, query url.Values) (*http.Response, error) {
	return c.getAs(ctx, userAgent, srv, path, query)
}

func (c *Client) getAs(ctx context.Context, agent string, srv config.Server, path string, query url.Values) (*http.Response, error) {
	u := srv.URL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, errors.New("invalid server URL")
	}
	req.Header.Set("User-Agent", agent)
	if srv.Username != "" || srv.Password != "" {
		req.SetBasicAuth(srv.Username, srv.Password)
	}
	cli := c.secure
	if srv.InsecureTLS {
		cli = c.insecure
	}
	resp, err := cli.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // the URL only adds noise for the user
		}
		return nil, err
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("go2rtc HTTP 401: check username and password")
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return nil, fmt.Errorf("go2rtc HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

func (c *Client) getJSON(ctx context.Context, srv config.Server, path string, v any) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	resp, err := c.get(ctx, srv, path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(v)
}

// Info checks that srv is reachable and returns its version.
func (c *Client) Info(ctx context.Context, srv config.Server) (Info, error) {
	var info Info
	err := c.getJSON(ctx, srv, "/api", &info)
	return info, err
}

// Streams lists the streams configured on srv, sorted by name.
func (c *Client) Streams(ctx context.Context, srv config.Server) ([]config.Stream, error) {
	var raw map[string]struct {
		Producers []struct {
			URL    string   `json:"url"`
			Medias []string `json:"medias"`
		} `json:"producers"`
	}
	if err := c.getJSON(ctx, srv, "/api/streams", &raw); err != nil {
		return nil, err
	}
	out := make([]config.Stream, 0, len(raw))
	for name, info := range raw {
		s := config.Stream{Name: name, HasURL: len(info.Producers) > 0}
		for _, p := range info.Producers {
			if s.URL == "" {
				s.URL = p.URL
			}
			s.Active = s.Active || len(p.Medias) > 0
			// From the view of go2rtc: it receives video and may send sound.
			s.TwoWay = s.TwoWay || strings.HasPrefix(p.URL, "tapo://") ||
				slices.ContainsFunc(p.Medias, func(m string) bool { return strings.HasPrefix(m, "audio, send") })
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Snapshot returns the current frame of a stream as JPEG, scaled to a width
// unless that is 0.
func (c *Client) Snapshot(ctx context.Context, srv config.Server, stream string, width int) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	query := url.Values{"src": {stream}}
	if width > 0 {
		query.Set("width", strconv.Itoa(width))
	}
	resp, err := c.get(ctx, srv, "/api/frame.jpeg", query)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSnapshot))
	if err == nil && len(data) == 0 {
		err = errors.New("go2rtc returned an empty snapshot")
	}
	return data, err
}

// MediaStream is an open fMP4 stream.
type MediaStream struct {
	Codecs string // MIME type including the codecs parameter
	Init   *fmp4.InitSegment

	parent   context.Context
	cancel   context.CancelFunc
	watchdog *time.Timer
	body     io.Closer
	r        *bufio.Reader
}

// OpenStream connects to /api/stream.mp4 and reads the init segment. The caller
// must Close the result. By default go2rtc passes on AAC only; with mp4=flac it
// also packs the G.711 and PCM sound of many cameras, which needs no encoder.
func (c *Client) OpenStream(parent context.Context, srv config.Server, stream string) (*MediaStream, error) {
	return c.openStream(parent, userAgent, srv, stream)
}

// OpenLive does the same for a browser that watches through the NVR.
func (c *Client) OpenLive(parent context.Context, srv config.Server, stream string) (*MediaStream, error) {
	return c.openStream(parent, liveAgent, srv, stream)
}

func (c *Client) openStream(parent context.Context, agent string, srv config.Server, stream string) (*MediaStream, error) {
	ctx, cancel := context.WithCancel(parent)
	ms := &MediaStream{parent: parent, cancel: cancel}
	ms.watchdog = time.AfterFunc(ConnectTimeout, cancel)

	resp, err := c.getAs(ctx, agent, srv, "/api/stream.mp4", url.Values{"src": {stream}, "mp4": {"flac"}})
	if err != nil {
		err = ms.explain(err)
		ms.Close()
		return nil, err
	}
	ms.body = resp.Body
	ms.r = bufio.NewReaderSize(resp.Body, 64*1024)
	if ms.Codecs = resp.Header.Get("Content-Type"); ms.Codecs == "" {
		ms.Codecs = defaultCodecs
	}
	if ms.Init, err = fmp4.ReadInitSegment(ms.r); err != nil {
		err = fmt.Errorf("read init segment: %w", ms.explain(err))
		ms.Close()
		return nil, err
	}
	return ms, nil
}

// Next blocks until the next media fragment arrives.
func (ms *MediaStream) Next() (*fmp4.Fragment, error) {
	for {
		moof, err := ms.box("moof")
		if err != nil {
			return nil, err
		}
		if moof == nil {
			continue
		}
		mdat, err := ms.box("mdat")
		if err != nil {
			return nil, err
		}
		if mdat == nil {
			continue
		}
		if frag, err := fmp4.ParseFragment(moof, mdat, ms.Init, time.Now()); err == nil {
			return frag, nil
		}
	}
}

// box reads one box and returns nil when it is not the wanted type.
func (ms *MediaStream) box(want string) ([]byte, error) {
	name, raw, err := fmp4.ReadBox(ms.r)
	if err != nil {
		return nil, ms.explain(err)
	}
	ms.watchdog.Reset(StallTimeout)
	if name != want {
		return nil, nil
	}
	return raw, nil
}

// explain tells a watchdog timeout apart from a regular cancellation.
func (ms *MediaStream) explain(err error) error {
	if errors.Is(err, context.Canceled) && ms.parent.Err() == nil {
		return ErrStalled
	}
	return err
}

func (ms *MediaStream) Close() {
	ms.watchdog.Stop()
	ms.cancel()
	if ms.body != nil {
		_ = ms.body.Close()
	}
}
