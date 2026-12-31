package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A finished file is sent in parts, and only who sees all of its cameras sees it.
func TestExports(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	boss := users + ",system-admin"
	i.want("boss", boss, "PUT", "/api/users/ann", `{"name":"Ann","level":"view","cameras":{"hall":"none"}}`, 200)
	i.want("boss", boss, "PUT", "/api/users/bob", `{"name":"Bob","level":"control"}`, 200)

	begin := func(user, groups, body string, want int) string {
		t.Helper()
		var res struct{ ID string }
		_ = json.Unmarshal([]byte(i.want(user, groups, "POST", "/api/exports", body, want)), &res)
		return res.ID
	}
	list := func(user, groups string) []string {
		t.Helper()
		return names(t, i.want(user, groups, "GET", "/api/exports", "", 200), "exports", "id")
	}
	id := begin("bob", users, `{"name":"yard_16x.gif","title":"GIF","cameras":["yard"],"size":8}`, 200)
	if id != "yard_16x.gif" {
		t.Fatalf("id = %q", id)
	}
	i.want("bob", users, "PUT", "/api/exports/"+id+"?offset=0", "GIF8", 200)
	if got := list("boss", boss); len(got) != 0 {
		t.Errorf("not finished, but listed: %v", got)
	}
	i.want("boss", boss, "PUT", "/api/exports/"+id+"?offset=4", "evil", 404)
	i.want("bob", users, "PUT", "/api/exports/"+id+"?offset=0", "GIF8", 409)
	i.want("bob", users, "PUT", "/api/exports/"+id+"?offset=4", "too long", 400)
	i.want("bob", users, "PUT", "/api/exports/"+id+"?offset=4", "9abc", 200)
	if got := i.want("ann", users, "GET", "/api/exports/"+id, "", 200); got != "GIF89abc" {
		t.Errorf("file = %q", got)
	}
	i.want("ann", users, "GET", "/api/exports/"+id+"/thumb.jpg", "", 404) // not a real GIF
	// The same name again, now with a camera that Ann must not see.
	both := begin("bob", users, `{"name":"yard_16x.gif","title":"Two","cameras":["yard","hall"],"size":1}`, 200)
	i.want("bob", users, "PUT", "/api/exports/"+both+"?offset=0", "x", 200)
	if got := list("ann", users); !slices.Equal(got, []string{id}) {
		t.Errorf("Ann sees %v", got)
	}
	i.want("ann", users, "GET", "/api/exports/"+both, "", 404)
	i.want("ann", users, "GET", "/api/exports/"+both+"/thumb.jpg", "", 404)
	i.want("ann", users, "DELETE", "/api/exports/"+both, "", 404)
	i.want("ann", users, "DELETE", "/api/exports/"+id, "", 403)
	i.want("ann", users, "POST", "/api/exports/"+id+"/title", `{"title":"Mine"}`, 403)
	i.want("ann", users, "POST", "/api/exports/"+both+"/title", `{"title":"Mine"}`, 404)
	i.want("bob", users, "POST", "/api/exports/"+id+"/title", `{"title":"  "}`, 400)
	i.want("bob", users, "POST", "/api/exports/"+id+"/title", `{"title":" Mačka: 1/2 "}`, 200)
	if got := names(t, i.want("ann", users, "GET", "/api/exports", "", 200), "exports", "title"); !slices.Equal(got, []string{"Mačka: 1/2"}) {
		t.Errorf("title = %q", got)
	}
	_, file, _ := i.server.exports.Find(id)
	if got := downloadName(file); got != "Mačka_ 1_2.gif" {
		t.Errorf("name for a download = %q", got)
	}
	i.want("ann", users, "POST", "/api/exports/original", `{"camera":"yard","title":"","from":"2026-01-01T00:00:00Z","to":"2026-01-01T01:00:00Z"}`, 403)
	i.want("bob", users, "POST", "/api/exports/original", `{"camera":"yard","title":"","from":"2020-01-01T00:00:00Z","to":"2020-01-01T01:00:00Z"}`, 404)
	begin("ann", users, `{"name":"a.gif","title":"","cameras":["yard"],"size":1}`, 403)

	for _, bad := range []string{`"a.html"`, `".gif"`, `"../../x"`, `""`} {
		begin("boss", boss, `{"name":`+bad+`,"title":"","cameras":["yard"],"size":1}`, 400)
	}
	begin("boss", boss, `{"name":"a.gif","title":"","cameras":[],"size":1}`, 400)
	begin("boss", boss, `{"name":"a.gif","title":"","cameras":["yard"],"size":99999999999}`, 400)
	if got := begin("boss", boss, `{"name":"../../x.mp4","title":"","cameras":["yard"],"size":1}`, 200); got != "______x.mp4" {
		t.Errorf("unsafe name %q", got)
	}

	dir := filepath.Join(i.cfg.Snapshot().DataDir, "exports")
	if err := os.WriteFile(filepath.Join(dir, "foreign.gif"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	i.want("boss", boss, "GET", "/api/exports/foreign.gif", "", 404)
	i.want("boss", boss, "GET", "/api/exports/"+id+".json", "", 404)
	i.want("boss", boss, "GET", "/api/exports/..%2f..%2fconfig.json", "", 404)

	i.want("bob", users, "DELETE", "/api/exports/"+both, "", 200) // his own
	i.want("boss", boss, "DELETE", "/api/exports/"+id, "", 200)
	if got := list("boss", boss); len(got) != 0 {
		t.Errorf("left: %v", got)
	}
}

// The NVR makes only what makes sense, and only for those who may control the cameras.
func TestMakeExport(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	boss := users + ",system-admin"
	i.want("boss", boss, "PUT", "/api/users/ann", `{"name":"Ann","level":"view"}`, 200)
	order := func(cameras, more string) string {
		now := time.Now()
		return `{"name":"a.mp4","title":"A","cameras":` + cameras + `,"from":"` + now.Add(-61*time.Minute).Format(time.RFC3339) + `","to":"` + now.Format(time.RFC3339) +
			`","speed":16,"fps":25,"columns":1,"width":640,"height":360` + more + `}`
	}
	i.want("ann", users, "POST", "/api/exports/make", order(`["yard"]`, ""), 403)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["nobody"]`, ""), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"speed":0`), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"labels":[{"png":"AAAA"}]`), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"sound":["yard"]`), 400) // 16 times as fast
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"edits":[{},{}]`), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"edits":[{"crop":{"x":0.8,"y":0,"size":0.5}}]`), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"edits":[{"covers":[{"x":-5,"y":0,"w":10,"h":10}]}]`), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"stamp":{"png":"AAAA"}`), 400)
	i.want("boss", boss, "POST", "/api/exports/make", order(`[]`, ""), 400)

	// The clip of the test is no video, so all is black, or it fails without ffmpeg.
	i.want("boss", boss, "POST", "/api/exports/make", order(`["yard"]`, `,"edits":[{"crop":{"x":0.5,"y":0,"size":0.5},"covers":[{"x":10,"y":10,"w":50,"h":40}]}]`), 200)
	for range 100 {
		var list struct {
			Exports []struct{ ID string }
			Jobs    []struct{ ID, State, Error string }
			Makes   bool
		}
		if err := json.Unmarshal([]byte(i.want("boss", boss, "GET", "/api/exports", "", 200)), &list); err != nil {
			t.Fatal(err)
		}
		if len(list.Jobs) == 0 || list.Jobs[0].State == "failed" {
			if done := len(list.Exports) == 1; done != list.Makes || !done && list.Jobs[0].Error == "" {
				t.Errorf("result = %+v", list)
			}
			i.want("ann", users, "DELETE", "/api/exports/a.mp4", "", 403)
			i.want("boss", boss, "DELETE", "/api/exports/a.mp4", "", 200)
			if got := i.want("boss", boss, "GET", "/api/exports", "", 200); strings.Contains(got, "a.mp4") {
				t.Errorf("left: %s", got)
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("it takes too long")
}
