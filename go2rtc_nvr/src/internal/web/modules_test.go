package web

import (
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	jsComment = regexp.MustCompile(`(?m)^\s*/\*(?s:.*?)\*/|(?:^|\s)//.*$`)
	jsImport  = regexp.MustCompile(`import \{([^}]*)\} from '\./([\w/]+\.js)';`)
	jsExport  = regexp.MustCompile(`(?m)^export (?:async )?(?:const|let|function|class) ([\w$]+)`)
	jsCall    = regexp.MustCompile(`(?m)(?:^|[^\w$.#])([A-Za-z_$][\w$]*)\(`)
)

// The page has no build step that would find a function that is called but never
// imported. It would fail only once somebody gets there.
func TestModulesImportWhatTheyCall(t *testing.T) {
	t.Parallel()
	files, err := fs.Glob(staticFS, "static/js/*.js")
	if err != nil || len(files) < 40 {
		t.Fatalf("%d modules: %v", len(files), err)
	}
	source, exports, all := map[string]string{}, map[string][]string{}, map[string]bool{}
	for _, file := range files {
		name := path.Base(file)
		source[name] = jsComment.ReplaceAllString(script(t, name), "")
		for _, m := range jsExport.FindAllStringSubmatch(source[name], -1) {
			exports[name] = append(exports[name], m[1])
			all[m[1]] = true
		}
	}
	// Functions of CSS that are called like ours.
	css := []string{"url", "translate"}
	for name, s := range source {
		imported := map[string]bool{}
		for _, m := range jsImport.FindAllStringSubmatch(s, -1) {
			for part := range strings.SplitSeq(m[1], ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				original, local, renamed := strings.Cut(part, " as ")
				if !renamed {
					local = original
				}
				imported[local] = true
				if source[m[2]] != "" && !slices.Contains(exports[m[2]], original) {
					t.Errorf("%s imports %s, which %s does not export", name, original, m[2])
				}
			}
		}
		body := jsImport.ReplaceAllString(s, "")
		for _, m := range jsCall.FindAllStringSubmatch(body, -1) {
			fn := m[1]
			if !all[fn] || imported[fn] || slices.Contains(css, fn) || slices.Contains(exports[name], fn) {
				continue
			}
			q := regexp.QuoteMeta(fn)
			own := regexp.MustCompile(`(?:const|let|function)\s+(?:[{\[][^=;]*)?` + q + `\b|[,(\[{]\s*` + q + `\s*[,)=\]}:]|\b` + q + ` =>|, ` + q + ` = |(?m)^\s*(?:async |get )?` + q + `\([^)]*\) \{`)
			if !own.MatchString(body) {
				t.Errorf("%s calls %s() without importing it", name, fn)
				imported[fn] = true // said once
			}
		}
	}
}

var (
	jsPlain  = regexp.MustCompile(`api\.(get|post|put|del)\('(api/[^'?]*)[^']*'(\s*\+ encodeURIComponent)?`)
	jsBelow  = regexp.MustCompile(`api\.(get|post|put|del)\((?:below\('(\w+)', |(cameraPath|clipPath)\()([^()]*?)(?:, ['` + "`" + `]([^'` + "`" + `]*)['` + "`" + `])?\)`)
	jsInText = regexp.MustCompile(`\$\{[^}]*\}`)
)

// What the page asks for has to exist: nobody else would notice before the user.
func TestCallsReachTheServer(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	files, _ := fs.Glob(staticFS, "static/js/*.js")
	methods := map[string]string{"get": "GET", "post": "POST", "put": "PUT", "del": "DELETE"}
	calls := map[string]string{} // method and address -> module
	for _, file := range files {
		name := path.Base(file)
		s := script(t, name)
		for _, m := range jsPlain.FindAllStringSubmatch(s, -1) {
			address := m[2]
			if m[3] != "" {
				address += "x"
			}
			calls[methods[m[1]]+" /"+address] = name
		}
		for _, m := range jsBelow.FindAllStringSubmatch(s, -1) {
			kind := m[2] + map[string]string{"cameraPath": "cameras", "clipPath": "recordings"}[m[3]]
			calls[methods[m[1]]+" /api/"+kind+"/x"+jsInText.ReplaceAllString(m[5], "x")] = name
		}
	}
	if len(calls) < 50 {
		t.Fatalf("only %d calls were found", len(calls))
	}
	for call, name := range calls {
		method, address, _ := strings.Cut(call, " ")
		if strings.HasPrefix(address, "/api/log") {
			continue // only without Home Assistant, see login_test.go
		}
		code, body := i.as("boss", users+",system-admin", method, address, "")
		if code == 405 || (code == 404 && !strings.HasPrefix(body, "{")) {
			t.Errorf("%s: %s = %d", name, call, code)
		}
	}
}
