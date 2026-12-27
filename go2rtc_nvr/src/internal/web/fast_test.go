package web

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The list has the fast timelapses of all cameras that somebody may see.
func TestListFast(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	from := time.Date(2026, 12, 20, 6, 0, 0, 0, time.Local)
	for _, cam := range []string{"yard", "cellar", "hall"} {
		dir := filepath.Join(i.cfg.Snapshot().DataDir, "timelapse", cam, "fast-20261220-060000")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range map[string]string{
			"info.json":               `{"from":"` + from.Format(time.RFC3339) + `","to":"` + from.Add(time.Hour).Format(time.RFC3339) + `","seconds":10}`,
			"2026-12-20T06-00-00.jpg": "1", "2026-12-20T06-00-10.jpg": "2", "2026-12-20T06-00-20.jpg": "3",
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	boss := users + ",system-admin"
	i.want("boss", boss, "PUT", "/api/users/ann", `{"name":"Ann","level":"view","cameras":{"cellar":"live","hall":"none"}}`, 200)
	i.want("boss", boss, "POST", "/api/cameras/hall/enable", `{"enabled":false}`, 200)
	if got := names(t, i.want("boss", boss, "GET", "/api/fast", "", 200), "runs", "camera_id"); !slices.Equal(got, []string{"cellar", "yard"}) {
		t.Errorf("administrator sees %v", got)
	}
	ann := i.want("ann", users, "GET", "/api/fast", "", 200)
	if got := names(t, ann, "runs", "camera_id"); !slices.Equal(got, []string{"yard"}) {
		t.Errorf("Ann sees %v", got)
	}
	if got := names(t, ann, "runs", "picture"); !slices.Equal(got, []string{"2026-12-20T06-00-10"}) {
		t.Errorf("picture = %v", got)
	}
}
