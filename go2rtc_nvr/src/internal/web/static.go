package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"io"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
)

//go:embed static
var staticFS embed.FS

var contentTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".png":  "image/png",

	".webmanifest": "application/manifest+json",
}

type asset struct {
	contentType string
	etag        string
	gz          []byte
	policy      string // of a page
}

func newAsset(name string, raw []byte) asset {
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	_, _ = zw.Write(raw)
	_ = zw.Close()
	sum := sha256.Sum256(raw)
	return asset{contentType: contentTypes[path.Ext(name)], etag: `W/"` + hex.EncodeToString(sum[:8]) + `"`, gz: bytes.Clone(gz.Bytes())}
}

var inline = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// policyOf lets a page run only the scripts that came with it. Should somebody ever
// smuggle one in, such as in the name of a camera, the browser refuses it. Older
// Safaris do not count a WebSocket of the same address as their own.
func policyOf(page []byte) string {
	scripts := "'self'"
	for _, m := range inline.FindAllSubmatch(page, -1) {
		sum := sha256.Sum256(m[1])
		scripts += " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	return "default-src 'self'; script-src " + scripts + "; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
		"media-src 'self' data: blob:; connect-src 'self' ws: wss: data: blob:; object-src 'none'; base-uri 'self'; form-action 'self'"
}

var linked = regexp.MustCompile(`(href|src)="((?:js/)?[\w-]+\.(?:css|js))"`)

// staticHandler serves the embedded UI. Pages are asked for each time, so an
// updated add-on never runs with a stale script. They refer to scripts and styles
// by an address that changes with the content (/v/<hash>/), which a browser keeps
// for good: opening the app again costs a single request.
func staticHandler() http.Handler {
	files := make(map[string][]byte)
	var names []string
	err := fs.WalkDir(staticFS, "static", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name = strings.TrimPrefix(name, "static/")
		names = append(names, name)
		files[name], err = staticFS.ReadFile("static/" + name)
		return err
	})
	if err != nil {
		panic(err) // embedded files are always readable
	}

	served, all := make(map[string][]byte), sha256.New()
	for _, name := range names {
		if path.Dir(name) == "js" {
			continue // comes with the page that needs it
		}
		served[name] = files[name]
		_, _ = all.Write(files[name])
		if path.Ext(name) == ".html" {
			for _, m := range linked.FindAllSubmatch(files[name], -1) {
				if script := string(m[2]); path.Dir(script) == "js" {
					served[script] = bundle(path.Base(script), files)
					_, _ = all.Write(served[script])
				}
			}
		}
	}
	version := "v/" + hex.EncodeToString(all.Sum(nil)[:8]) + "/"
	assets := make(map[string]asset, len(served))
	for name, raw := range served {
		if path.Ext(name) == ".html" {
			raw = linked.ReplaceAll(raw, []byte(`$1="`+version+`$2"`))
		}
		a := newAsset(name, raw)
		if path.Ext(name) == ".html" {
			a.policy = policyOf(raw)
		}
		assets[name] = a
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		cache := "no-cache"
		if rest, ok := strings.CutPrefix(name, "v/"); ok {
			// A page from before an update gets the current file, but does not keep it.
			if strings.HasPrefix(name, version) {
				cache = "public, max-age=31536000, immutable"
			}
			_, name, _ = strings.Cut(rest, "/")
		}
		a, found := assets[name]
		if !found {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", a.contentType)
		if a.policy != "" {
			h.Set("Content-Security-Policy", a.policy)
		}
		h.Set("Cache-Control", cache)
		h.Set("ETag", a.etag)
		h.Set("Vary", "Accept-Encoding")
		if r.Header.Get("If-None-Match") == a.etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			h.Set("Content-Encoding", "gzip")
			_, _ = w.Write(a.gz)
		} else if zr, err := gzip.NewReader(bytes.NewReader(a.gz)); err == nil { // hardly anybody
			_, _ = io.Copy(w, zr)
		}
	})
}
