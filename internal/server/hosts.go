package server

import (
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"github.com/marquiz/mythtv-webui/internal/guide"
)

// checkHost refuses requests for a hostname that is not the guide's. Without
// this, a website could point its own name to the guide's address (DNS
// rebinding), and its pages would count as the same site.
func checkHost(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := &url.URL{Host: r.Host}
		name := host.Hostname()
		if !isAllowedHost(name, allowed) {
			writeError(w, &apiError{status: http.StatusForbidden, code: guide.ErrorUnknownHost, msg: "unknown hostname",
				detail: "to use the guide with this name, add it to ALLOWED_HOSTS: " + name})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isAllowedHost tells if a hostname is in the list, or cannot belong to a
// website: an IP address, or a name without a dot such as localhost.
func isAllowedHost(name string, allowed []string) bool {
	if _, err := netip.ParseAddr(name); err == nil {
		return true
	}
	if !strings.Contains(name, ".") {
		return true
	}
	for _, a := range allowed {
		if strings.EqualFold(name, a) {
			return true
		}
	}
	return false
}
