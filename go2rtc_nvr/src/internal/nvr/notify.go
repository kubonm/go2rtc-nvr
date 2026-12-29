package nvr

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

const notifyTimeout = 20 * time.Second

var notifyRetry = 15 * time.Second // a variable only for tests

// Notifier tells a topic of ntfy that something moves. It sends the snapshot
// that was made as the thumbnail of the clip anyway, so it costs nothing extra.
type Notifier struct {
	cfg     *config.Config
	history *History
	client  *http.Client
	ctx     context.Context

	mu   sync.Mutex
	last map[string]time.Time // by camera ID
}

func newNotifier(ctx context.Context, cfg *config.Config, history *History) *Notifier {
	return &Notifier{cfg: cfg, history: history, ctx: ctx, client: &http.Client{Timeout: notifyTimeout}, last: make(map[string]time.Time)}
}

type message struct {
	cameraID, title, text string
	at                    time.Time
	picture               []byte // JPEG, may be missing
}

// Only lists the things that messages about a camera wait for, nil when they are
// sent for every motion or not at all.
func (n *Notifier) Only(cameraID string) []string {
	if n == nil {
		return nil
	}
	if c := n.cfg.Notify(); c.Enabled && !slices.Contains(c.Muted, cameraID) && n.cfg.Recognition(cameraID).Enabled {
		return c.Only
	}
	return nil
}

// Motion sends a message in the background, unless there was one a while ago.
// seen is what the picture shows, as far as it is known.
func (n *Notifier) Motion(cameraID, name string, at time.Time, picture []byte, seen Seen) {
	if n == nil {
		return
	}
	c := n.cfg.Notify()
	if !c.Enabled || slices.Contains(c.Muted, cameraID) {
		return
	}
	n.mu.Lock()
	last, before := n.last[cameraID]
	if before && at.Sub(last) < time.Duration(c.Pause)*time.Minute {
		n.mu.Unlock()
		return
	}
	n.last[cameraID] = at
	n.mu.Unlock()

	msg := message{cameraID: cameraID, title: name, text: notifyText(c.Lang).about(seen) + " " + at.Local().Format("15:04:05"), at: at, picture: picture}
	go func() {
		err := n.send(n.ctx, c, msg)
		if err != nil && n.ctx.Err() == nil {
			select { // once more, the internet connection may be back
			case <-n.ctx.Done():
				return
			case <-time.After(notifyRetry):
			}
			err = n.send(n.ctx, c, msg)
		}
		if err != nil && n.ctx.Err() == nil {
			log.Printf("[notify] %v", err)
			n.history.failed(HistoryNotify, cameraID, name, err.Error())
		}
	}()
}

type notifyTexts struct{ motion, test, person, animal, vehicle string }

func (t notifyTexts) about(seen Seen) string {
	for _, thing := range []struct{ name, text string }{{vision.Person, t.person}, {vision.Vehicle, t.vehicle}, {vision.Animal, t.animal}} {
		if slices.Contains(seen.Things, thing.name) {
			return thing.text
		}
	}
	return t.motion
}

// notifyText is in the language that the administrator had when they saved the settings.
func notifyText(lang string) notifyTexts {
	switch lang {
	case "sk":
		return notifyTexts{"Pohyb o", "Upozornenia fungujú", "Osoba o", "Zviera o", "Vozidlo o"}
	case "cs":
		return notifyTexts{"Pohyb v", "Upozornění fungují", "Osoba v", "Zvíře v", "Vozidlo v"}
	case "de":
		return notifyTexts{"Bewegung um", "Benachrichtigungen funktionieren", "Person um", "Tier um", "Fahrzeug um"}
	}
	return notifyTexts{"Motion at", "Notifications work", "Person at", "Animal at", "Vehicle at"}
}

// Test sends a message with the given settings and waits for the answer.
func (n *Notifier) Test(ctx context.Context, c config.Notify) error {
	return n.send(ctx, c, message{title: n.cfg.Snapshot().ServerName, text: notifyText(c.Lang).test})
}

func (n *Notifier) send(ctx context.Context, c config.Notify, msg message) error {
	status, err := n.post(ctx, c, msg)
	// A server of one's own may not accept files, and ntfy.sh limits their size.
	if err != nil && len(msg.picture) > 0 && (status == http.StatusBadRequest || status == http.StatusRequestEntityTooLarge || status == http.StatusTooManyRequests) {
		msg.picture = nil
		_, err = n.post(ctx, c, msg)
	}
	return err
}

func (n *Notifier) post(ctx context.Context, c config.Notify, msg message) (status int, err error) {
	body := []byte(msg.text)
	if len(msg.picture) > 0 {
		body = msg.picture
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return 0, errors.New("invalid address of the topic")
	}
	h := req.Header
	h.Set("Title", encodeHeader(msg.title))
	h.Set("Tags", "movie_camera")
	if len(msg.picture) > 0 {
		h.Set("Message", encodeHeader(msg.text))
		h.Set("Filename", config.SanitizeID(msg.cameraID)+".jpg")
	}
	if c.Link != "" && msg.cameraID != "" {
		h.Set("Click", c.Link+"playback/"+url.PathEscape(msg.cameraID)+"/"+msg.at.UTC().Format("2006-01-02T15:04:05Z"))
	} else if c.Link != "" {
		h.Set("Click", c.Link)
	}
	if user, password, basic := strings.Cut(c.Token, ":"); basic {
		req.SetBasicAuth(user, password)
	} else if c.Token != "" {
		h.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := n.client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // without the address of the topic, which works like a password
		}
		return 0, fmt.Errorf("ntfy: %w", err)
	}
	defer resp.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("ntfy answered %s: %s", resp.Status, strings.TrimSpace(string(answer)))
	}
	return resp.StatusCode, nil
}

// encodeHeader allows other letters than English ones, see RFC 2047. The encoder
// of the standard library breaks long texts into lines, which HTTP forbids.
func encodeHeader(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return r < ' ' || r > '~' }) {
		return s
	}
	return "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(s)) + "?="
}
