package tools

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
)

// readEndpoints are the only paths under /api/v1/ the server requests.
var readEndpoints = []string{
	"query",
	"query_range",
	"labels",
	"label/*/values",
	"metadata",
	"targets",
	"alerts",
}

// readOnlyTransport refuses every request outside readEndpoints, redirects
// included, and stops reading a response at maxBytes.
type readOnlyTransport struct {
	base     *url.URL
	maxBytes int64
	next     http.RoundTripper
}

// RoundTrip sends r if it is allowed.
func (t *readOnlyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	endpoint, ok := t.endpoint(r.URL)
	if !ok {
		if r.Body != nil {
			_ = r.Body.Close()
		}
		return nil, fmt.Errorf("refused a request to %s, which is not a read endpoint of PROM_MCP_URL", r.URL.Path)
	}
	if endpoint == "targets" {
		// Dropped targets can outweigh the active ones many times over.
		r = r.Clone(r.Context())
		r.URL.RawQuery = "state=active"
	}
	resp, err := t.next.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	resp.Body = http.MaxBytesReader(nil, resp.Body, t.maxBytes)
	return resp, nil
}

func (t *readOnlyTransport) endpoint(u *url.URL) (string, bool) {
	endpoint, ok := strings.CutPrefix(u.Path, strings.TrimRight(t.base.Path, "/")+"/api/v1/")
	return endpoint, ok && u.Hostname() == t.base.Hostname() && slices.ContainsFunc(readEndpoints, func(pattern string) bool {
		match, _ := path.Match(pattern, endpoint)
		return match
	})
}
