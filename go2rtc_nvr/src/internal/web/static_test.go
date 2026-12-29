package web

import (
	"io/fs"
	"net/http/httptest"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestStaticFilesCanBeKept(t *testing.T) {
	t.Parallel()
	h := staticHandler()
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	link := regexp.MustCompile(`(?:href|src)="(v/[^"]+)"`)
	for page, least := range map[string]int{"/": 2, "/login.html": 2, "/card.html": 1} {
		w := get(page)
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d %s", page, w.Code, w.Header().Get("Cache-Control"))
		}
		html, seen := w.Body.String(), map[string]bool{}
		for _, m := range link.FindAllStringSubmatch(html, -1) {
			if file := get("/" + m[1]); file.Code != 200 || !strings.Contains(file.Header().Get("Cache-Control"), "immutable") {
				t.Errorf("%s of %s: %d", m[1], page, file.Code)
			}
			if seen[m[1]] {
				t.Errorf("%s names %s twice", page, m[1])
			}
			seen[m[1]] = true
		}
		if len(seen) < least || strings.Contains(html, `src="js/`) || strings.Contains(html, `href="style.css"`) {
			t.Errorf("%s names only %d files", page, len(seen))
		}
	}
	// A page that was open during an update.
	for path, code := range map[string]int{"/v/0123/js/lang/cs.js": 200, "/v/0123/js/none.js": 404, "/v/0123": 404, "/js/main.js": 200, "/js/util.js": 404} {
		if w := get(path); w.Code != code || (code == 200 && w.Header().Get("Cache-Control") != "no-cache") {
			t.Errorf("%s: %d %s", path, w.Code, w.Header().Get("Cache-Control"))
		}
	}
}

func TestBundle(t *testing.T) {
	t.Parallel()
	list, err := fs.Glob(staticFS, "static/js/*.js")
	if err != nil {
		t.Fatal(err)
	}
	files, needs := make(map[string][]byte), make(map[string][]string)
	lines := regexp.MustCompile(`(?m)^(import|export)\b`)
	for _, name := range list {
		file := path.Base(name)
		raw, _ := staticFS.ReadFile(name)
		files["js/"+file] = raw
		imports, exports := importLine.FindAllSubmatch(raw, -1), exportLine.FindAll(raw, -1)
		if n := len(lines.FindAll(raw, -1)); n != len(imports)+len(exports) {
			t.Errorf("%s has %d imports and exports, of which only %d are understood", file, n, len(imports)+len(exports))
		}
		for _, m := range imports {
			needs[file] = append(needs[file], string(m[3])+".js")
		}
	}
	var visit func(file string, above []string)
	visit = func(file string, above []string) {
		if slices.Contains(above, file) {
			t.Fatalf("modules that need each other: %v", append(above, file))
		}
		for _, next := range needs[file] {
			if files["js/"+next] == nil {
				t.Errorf("%s needs %s, which does not exist", file, next)
			}
			visit(next, append(slices.Clone(above), file))
		}
	}
	visit("main.js", nil)

	script := string(bundle("main.js", files))
	if lines.MatchString(script) {
		t.Error("an import or export was left")
	}
	for module, begin := range map[string]string{"main": "await (async () =>", "i18n": "await (async () =>", "back": "(() =>"} {
		if !strings.Contains(script, "const $$"+module+" = "+begin) {
			t.Errorf("%s does not begin with %s", module, begin)
		}
	}
	if util, main := strings.Index(script, "const $$util ="), strings.Index(script, "const $$main ="); util < 0 || main < util || strings.Count(script, "const $$util =") != 1 {
		t.Error("the order of modules is wrong")
	}
}
