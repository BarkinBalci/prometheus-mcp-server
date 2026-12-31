package tools

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/config"
)

// DefaultLimit is how many items a tool returns when the caller names no limit.
const DefaultLimit = 100

// maxConns bounds the queries Prometheus runs for this server at once.
const maxConns = 5

// Prometheus is the API every tool reads through.
type Prometheus struct {
	v1.API
	cfg config.Config
}

// Connect creates the client. It sends nothing, so a Prometheus that is down
// doesn't fail startup.
func Connect(cfg config.Config) (*Prometheus, error) {
	base, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, errors.New("invalid PROM_MCP_URL") // url.Parse's message quotes the URL
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = maxConns
	client, err := api.NewClient(api.Config{
		Address:      cfg.URL,
		RoundTripper: &readOnlyTransport{base: base, maxBytes: cfg.MaxResponseBytes, next: transport},
	})
	if err != nil {
		return nil, errors.New("invalid PROM_MCP_URL")
	}
	return &Prometheus{API: v1.NewAPI(errorClient{client}), cfg: cfg}, nil
}

// Timeout is the evaluation timeout sent with every query.
func (p *Prometheus) Timeout() time.Duration { return p.cfg.Timeout }

// Limit applies the configured maximum to a requested limit, where 0 or less
// means fallback.
func (p *Prometheus) Limit(requested, fallback int) int {
	if requested <= 0 {
		requested = fallback
	}
	return min(requested, p.cfg.MaxResults)
}

// FetchLimit asks Prometheus for one item more than limit, which shows
// whether there are more. Versions without the parameter ignore it.
func FetchLimit(limit int) v1.Option {
	return v1.WithLimit(uint64(max(limit, 0)) + 1)
}

// errorClient returns the error Prometheus describes in any failed response,
// such as a query timeout. The API library reads it only from a 400 or 422.
type errorClient struct{ api.Client }

// Do sends req and decodes the error of a failed response.
func (c errorClient) Do(ctx context.Context, req *http.Request) (*http.Response, []byte, error) {
	resp, body, err := c.Client.Do(ctx, req)
	if err != nil || resp.StatusCode < http.StatusBadRequest {
		return resp, body, err
	}
	var failure struct {
		Type v1.ErrorType `json:"errorType"`
		Msg  string       `json:"error"`
	}
	if json.Unmarshal(body, &failure) == nil && failure.Type != "" {
		err = &v1.Error{Type: failure.Type, Msg: failure.Msg}
	}
	return resp, body, err
}
