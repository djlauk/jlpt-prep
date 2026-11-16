package server

import (
	"net"
	"net/http"
	"strings"
)

// The server has no authentication, so two browser attacks must be blocked:
//
//   - Cross-site requests: another website open in the browser sends a write
//     request (form post, fetch) to 127.0.0.1. http.CrossOriginProtection
//     rejects unsafe methods whose Sec-Fetch-Site or Origin is foreign.
//   - DNS rebinding: a foreign host name resolves to 127.0.0.1, which makes
//     the attacker's page same-origin with the server. Its requests carry the
//     foreign name in Host, so only loopback names are accepted.
//
// Requests without these headers (curl, scripts) are not from a browser and
// pass the cross-site check.

// loopbackHosts are the accepted Host names. Any port is allowed: the Vite
// dev proxy forwards the browser's Host (port 5173) unchanged.
var loopbackHosts = []string{Host, "localhost", "::1"}

func isLoopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	for _, h := range loopbackHosts {
		if strings.EqualFold(host, h) {
			return true
		}
	}
	return false
}

func (s *Server) guard(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.log.Warn("cross-site request rejected", "method", r.Method, "path", r.URL.Path, "origin", r.Header.Get("Origin"))
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-site request rejected"})
	}))
	checked := cop.Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			s.log.Warn("foreign host rejected", "host", r.Host, "path", r.URL.Path)
			writeJSON(w, http.StatusMisdirectedRequest, map[string]string{"error": "host not allowed"})
			return
		}
		checked.ServeHTTP(w, r)
	})
}
