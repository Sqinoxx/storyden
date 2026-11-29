package push

import (
	"net/url"
	"strings"
)

const (
	maxEndpointLength = 2048
	maxKeyLength      = 256
)

var pushServiceHosts = []string{
	"fcm.googleapis.com",
	"android.googleapis.com",
	"updates.push.services.mozilla.com",
	"push.services.mozilla.com",
	"web.push.apple.com",
	"push.apple.com",
	"notify.windows.com",
}

func ValidEndpoint(endpoint string) bool {
	if len(endpoint) > maxEndpointLength {
		return false
	}

	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}

	host := strings.ToLower(u.Hostname())
	for _, h := range pushServiceHosts {
		if host == h || strings.HasSuffix(host, "."+h) {
			return true
		}
	}

	return false
}
