package tools

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadOnlyTransport(t *testing.T) {
	cases := []struct {
		name    string
		url     string
		allowed bool
	}{
		{"query", "http://prom:9090/base/api/v1/query", true},
		{"label values", "http://prom:9090/base/api/v1/label/job/values", true},
		{"admin endpoint", "http://prom:9090/base/api/v1/admin/tsdb/delete_series", false},
		{"config", "http://prom:9090/base/api/v1/status/config", false},
		{"lifecycle endpoint", "http://prom:9090/base/-/reload", false},
		{"dot segments", "http://prom:9090/base/api/v1/query/../admin/tsdb/snapshot", false},
		{"escaped slash in a label", "http://prom:9090/base/api/v1/label/a%2Fb/values", false},
		{"outside the base path", "http://prom:9090/api/v1/query", false},
		{"another host", "http://other:9090/base/api/v1/query", false},
	}
	base, err := url.Parse("http://prom:9090/base/")
	require.NoError(t, err)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sent := false
			next := roundTripper(func(*http.Request) (*http.Response, error) {
				sent = true
				return &http.Response{Body: http.NoBody}, nil
			})
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.url, strings.NewReader("query=up"))
			res, err := (&readOnlyTransport{base: base, maxBytes: 1, next: next}).RoundTrip(r)
			if err == nil {
				require.NoError(t, res.Body.Close())
			}
			assert.Equal(t, tc.allowed, err == nil)
			assert.Equal(t, tc.allowed, sent)
		})
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
