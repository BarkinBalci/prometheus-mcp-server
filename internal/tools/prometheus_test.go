package tools

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/config"
)

func TestFailedResponses(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"query timeout", http.StatusServiceUnavailable, `{"status":"error","errorType":"timeout","error":"query timed out"}`, "timeout: query timed out"},
		{"internal error", http.StatusInternalServerError, `{"status":"error","errorType":"internal","error":"corrupt block"}`, "internal: corrupt block"},
		{"bad query", http.StatusBadRequest, `{"status":"error","errorType":"bad_data","error":"parse error"}`, "bad_data: parse error"},
		{"proxy error page", http.StatusServiceUnavailable, "<html>Service Unavailable</html>", "server_error: server error: 503"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			p, err := Connect(config.Config{URL: srv.URL, MaxResponseBytes: 1 << 10})
			require.NoError(t, err)
			_, _, _, err = p.Query(t.Context(), "up", time.Now())
			assert.EqualError(t, err, tc.want)
		})
	}
}
