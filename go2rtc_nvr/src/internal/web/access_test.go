package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIngressOnly(t *testing.T) {
	t.Parallel()
	h := IngressOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	for addr, want := range map[string]int{
		"172.30.32.2:41000":          200,
		"[::ffff:172.30.32.2]:41000": 200,
		"127.0.0.1:5000":             200,
		"[::1]:5000":                 200,
		"172.30.32.1:41000":          403,
		"192.168.1.20:41000":         403,
		"garbage":                    403,
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = addr
		req.Header.Set("X-Forwarded-For", "172.30.32.2") // must not be trusted
		req.Header.Set("X-Ingress-Path", "/x")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", addr, rec.Code, want)
		}
	}
}
