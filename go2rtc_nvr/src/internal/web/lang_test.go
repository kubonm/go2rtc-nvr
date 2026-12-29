package web

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	textLine    = regexp.MustCompile(`(?m)^  ([a-z][a-z0-9_]*): (.+),$`)
	placeholder = regexp.MustCompile(`\{[a-z]+\}`)
	htmlTag     = regexp.MustCompile(`</?[a-z0-9]+>`)
	usedKey     = regexp.MustCompile(`\bt\('([a-z][a-z0-9_]*)'[,)]`)
)

func script(t *testing.T, name string) string {
	t.Helper()
	raw, err := staticFS.ReadFile("static/js/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// texts reads "key: value," lines of an object and reports keys that are there twice.
func texts(t *testing.T, name, source, begin string) map[string]string {
	t.Helper()
	_, body, ok := strings.Cut(source, begin)
	if !ok {
		t.Fatalf("%s: no %q", name, begin)
	}
	body, _, _ = strings.Cut(body, "\n};")
	out := make(map[string]string)
	for _, m := range textLine.FindAllStringSubmatch(body, -1) {
		if _, twice := out[m[1]]; twice {
			t.Errorf("%s: %s is there twice", name, m[1])
		}
		out[m[1]] = m[2]
	}
	return out
}

func distinct(re *regexp.Regexp, s string) []string {
	found := re.FindAllString(s, -1)
	slices.Sort(found)
	return slices.Compact(found)
}

func TestTranslations(t *testing.T) {
	t.Parallel()
	english := texts(t, "i18n.js", script(t, "i18n.js"), "const T = {\n")
	if len(english) < 400 {
		t.Fatalf("only %d texts were read", len(english))
	}
	guide := script(t, "help.js")
	topics := regexp.MustCompile(`(?m)^  \{ id: '([a-z]+)'`).FindAllStringSubmatch(guide, -1)
	if len(topics) != 14 {
		t.Fatalf("%d topics of the guide", len(topics))
	}
	for _, lang := range []string{"cs", "de"} {
		name := "lang/" + lang + ".js"
		source := script(t, name)
		own := texts(t, name, source, "export const texts = {\n")
		for key, text := range english {
			if own[key] == "" {
				t.Errorf("%s: %s is missing", name, key)
			} else if want, got := distinct(placeholder, text), distinct(placeholder, own[key]); !slices.Equal(want, got) {
				t.Errorf("%s: %s has %q instead of %q", name, key, got, want)
			}
		}
		for key := range own {
			if english[key] == "" {
				t.Errorf("%s: %s is not used", name, key)
			}
		}
		_, help, _ := strings.Cut(source, "export const help = {\n")
		for i, topic := range topics {
			_, text, ok := strings.Cut(help, "\n  "+topic[1]+": [")
			if i == 0 {
				_, text, ok = strings.Cut(help, "  "+topic[1]+": [")
			}
			if !ok {
				t.Errorf("%s: the guide misses %s", name, topic[1])
				continue
			}
			text, _, _ = strings.Cut(text, "`],")
			_, source, _ := strings.Cut(guide, "id: '"+topic[1]+"'")
			_, source, _ = strings.Cut(source, "en: [")
			source, _, _ = strings.Cut(source, "`],")
			for _, tag := range []string{"<li>", "<h4>", "<dt>", "<p>"} {
				if want, got := strings.Count(source, tag), strings.Count(text, tag); want != got {
					t.Errorf("%s: %s of the guide has %d %s instead of %d", name, topic[1], got, tag, want)
				}
			}
			open := 0
			for _, tag := range htmlTag.FindAllString(text, -1) {
				if strings.HasPrefix(tag, "</") {
					open--
				} else {
					open++
				}
			}
			if open != 0 {
				t.Errorf("%s: %s of the guide has an unclosed tag", name, topic[1])
			}
		}
	}
	// A key that nobody has defined would be shown as it is.
	_ = fs.WalkDir(staticFS, "static/js", func(path string, d fs.DirEntry, _ error) error {
		if d.IsDir() || !strings.HasSuffix(path, ".js") {
			return nil
		}
		raw, _ := staticFS.ReadFile(path)
		for _, m := range usedKey.FindAllStringSubmatch(string(raw), -1) {
			if english[m[1]] == "" {
				t.Errorf("%s: no text %s", path, m[1])
			}
		}
		return nil
	})
}
