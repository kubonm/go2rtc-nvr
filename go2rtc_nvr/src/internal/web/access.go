package web

import (
	"log"
	"net/http"
	"net/netip"
	"strings"
	"sync"
)

// supervisor is the address all Home Assistant ingress requests come from.
var supervisor = netip.MustParseAddr("172.30.32.2")

// IngressOnly admits only requests that came through the Home Assistant sidebar,
// where the user is already signed in, and programs on the same machine.
func IngressOnly(next http.Handler) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if peer, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
			if ip := peer.Addr().Unmap(); ip == supervisor || ip.IsLoopback() {
				next.ServeHTTP(w, r)
				return
			}
		}
		once.Do(func() {
			log.Printf("[web] direct access from %s rejected, see the add-on option ingress_only", r.RemoteAddr)
		})
		if !strings.Contains(r.Header.Get("Accept"), "text/html") {
			_ = writeJSON(w, http.StatusForbidden, map[string]string{"error": "available only through Home Assistant"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(ingressOnlyPage))
	})
}

const ingressOnlyPage = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>go2rtc NVR</title></head>
<body style="font:16px/1.5 system-ui,sans-serif;max-width:34em;margin:15vh auto;padding:0 1em">
<h1>go2rtc NVR</h1>
<p>Open the NVR in the Home Assistant sidebar. Direct access can be allowed by turning off <b>ingress_only</b> in the add-on configuration.</p>
<p lang="sk">NVR otvorte v bočnom paneli Home Assistanta. Priamy prístup povolíte vypnutím voľby <b>ingress_only</b> v nastaveniach doplnku.</p>
</body></html>`
