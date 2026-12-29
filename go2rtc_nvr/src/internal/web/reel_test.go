package web

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/testmedia"
)

func TestTimelapseOfClips(t *testing.T) {
	i := newIngress(t)
	i.want("boss", "system-admin", "PUT", "/api/users/ann", `{"name":"Ann","level":"none","cameras":{"yard":"view","cellar":"live"}}`, 200)
	media := testmedia.Init()
	for n := range 125 { // 5 s
		media = append(media, testmedia.Frame(n, 60)...)
	}
	recordings := filepath.Join(i.cfg.Snapshot().DataDir, "recordings")
	if err := os.WriteFile(filepath.Join(recordings, "yard", "clip.mp4"), media, 0o600); err != nil {
		t.Fatal(err)
	}
	q := func(every string) string {
		return "?" + url.Values{"from": {time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)}, "to": {time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}, "trigger": {"motion"}, "every": {every}}.Encode()
	}
	var found nvr.Reel
	if err := json.Unmarshal([]byte(i.want("ann", users, "GET", "/api/cameras/yard/reel"+q("2"), "", 200)), &found); err != nil {
		t.Fatal(err)
	}
	if len(found.Times) != 3 || found.Clips != 1 || found.SizeBytes != 180 {
		t.Errorf("found %+v", found)
	}
	video := i.want("ann", users, "GET", "/api/cameras/yard/reel.mp4"+q("2")+"&fps=5", "", 200)
	if x, err := fmp4.ReadClip(bytes.NewReader([]byte(video))); err != nil || x.VideoDuration() != .6 {
		t.Errorf("the video cannot be read: %v", err)
	}
	i.want("ann", users, "GET", "/api/cameras/yard/reel"+q("-1"), "", 400)
	i.want("ann", users, "GET", "/api/cameras/yard/reel", "", 400)
	i.want("ann", users, "GET", "/api/cameras/cellar/reel"+q("2"), "", 403)
	i.want("ann", users, "GET", "/api/cameras/cellar/reel.mp4"+q("2"), "", 403)
	i.want("boss", "system-admin", "GET", "/api/cameras/hall/reel.mp4"+q("2"), "", 404) // its clip is damaged
}
