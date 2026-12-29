package nvr

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
)

type sent struct {
	header http.Header
	body   string
}

// fakeNtfy answers with the given statuses, then with 200.
func fakeNtfy(t *testing.T, statuses ...int) (string, chan sent) {
	got := make(chan sent, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		got <- sent{r.Header, string(raw)}
		if len(statuses) > 0 {
			w.WriteHeader(statuses[0])
			statuses = statuses[1:]
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/topic", got
}

func newTestNotifier(t *testing.T, n config.Notify) *Notifier {
	cfg := config.New()
	n.Enabled = true
	if err := cfg.Update(func(d *config.Data) error { d.Notify = n; return nil }); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return newNotifier(ctx, cfg, OpenHistory(""))
}

func next(t *testing.T, got chan sent) sent {
	t.Helper()
	select {
	case s := <-got:
		return s
	case <-time.After(5 * time.Second):
		t.Fatal("no message")
		return sent{}
	}
}

func TestMotionMessage(t *testing.T) {
	url, got := fakeNtfy(t)
	n := newTestNotifier(t, config.Notify{URL: url, Token: "tk_x", Pause: 5, Muted: []string{"quiet"}, Link: "https://nvr.example/#", Lang: "sk"})
	at := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	n.Motion("yard", "Dvor č. 1", at, []byte("jpeg"), Seen{})
	m := next(t, got)
	if m.body != "jpeg" || m.header.Get("Filename") != "yard.jpg" || m.header.Get("Authorization") != "Bearer tk_x" {
		t.Errorf("message = %+v", m)
	}
	if want := "https://nvr.example/#playback/yard/2026-12-25T10:00:00Z"; m.header.Get("Click") != want {
		t.Errorf("click = %s", m.header.Get("Click"))
	}
	if !strings.HasPrefix(m.header.Get("Title"), "=?UTF-8?B?") {
		t.Errorf("title = %s", m.header.Get("Title"))
	}

	n.Motion("yard", "Yard", at.Add(4*time.Minute), nil, Seen{}) // too early
	n.Motion("quiet", "Quiet", at, nil, Seen{})
	n.Motion("street", "Street", at, nil, Seen{})
	if m := next(t, got); m.header.Get("Title") != "Street" || !strings.HasPrefix(m.body, "Pohyb o ") {
		t.Errorf("message = %+v", m)
	}
	n.Motion("yard", "Yard", at.Add(5*time.Minute), nil, Seen{})
	if m := next(t, got); m.header.Get("Title") != "Yard" {
		t.Errorf("message = %+v", m)
	}
}

func TestMessageWithoutAttachments(t *testing.T) {
	url, got := fakeNtfy(t, 400)
	newTestNotifier(t, config.Notify{URL: url}).Motion("yard", "Yard", time.Now(), []byte("jpeg"), Seen{})
	next(t, got)
	if m := next(t, got); !strings.HasPrefix(m.body, "Motion at ") {
		t.Errorf("the text alone should follow, got %+v", m)
	}
}

func TestFailedMessageIsInHistory(t *testing.T) {
	old := notifyRetry
	notifyRetry = time.Millisecond
	t.Cleanup(func() { notifyRetry = old })
	url, got := fakeNtfy(t, 403, 403)
	n := newTestNotifier(t, config.Notify{URL: url})
	n.Motion("yard", "Yard", time.Now(), nil, Seen{})
	next(t, got)
	next(t, got)
	eventually(t, "the failure in the history", func() bool {
		h := n.history.List()
		return len(h) == 1 && h[0].Kind == HistoryNotify && !strings.Contains(h[0].Text, "topic")
	})
	if err := n.Test(context.Background(), config.Notify{URL: "http://127.0.0.1:1/secret-topic"}); err == nil || strings.Contains(err.Error(), "secret-topic") {
		t.Errorf("err = %v", err)
	}
}

func TestMotionClipIsAnnounced(t *testing.T) {
	url, got := fakeNtfy(t)
	r := newRig(t, config.ModeOff, nil)
	r.mu.Lock()
	r.notify = newTestNotifier(t, config.Notify{URL: url})
	r.mu.Unlock()
	eventually(t, "a clip", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.startClipLocked(triggerMotion, 1, nil, r.ring.SnapshotFromFirstKeyframe()) == nil
	})
	if m := next(t, got); m.header.Get("Filename") != "cam1.jpg" || len(m.body) < 100 {
		t.Errorf("the message has no picture: %v, %d bytes", m.header, len(m.body))
	}
}

func TestWhoDidWhat(t *testing.T) {
	h := OpenHistory("")
	h.changed("Ann", "camera", "Yard")
	h.changed("Ann", "camera", "Yard")
	h.changed("Bob", "camera", "Yard")
	h.deleted("user", "Ann", 2, 10)
	h.deleted("user", "Ann", 1, 5)
	h.deleted("user", "Bob", 1, 5)
	l := h.List()
	if len(l) != 4 || l[0].User != "Bob" || l[1].Count != 3 || l[1].Bytes != 15 || l[2].User != "Bob" || l[3].Count != 2 {
		t.Errorf("history = %+v", l)
	}
}
