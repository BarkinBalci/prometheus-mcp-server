//go:build integration

package support

import (
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/config"
	"github.com/BarkinBalci/prometheus-mcp-server/internal/server"
	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

// Config returns the default configuration for url, as the server would load
// it with only PROM_MCP_URL set.
func Config(t *testing.T, url string) config.Config {
	t.Helper()
	cfg, err := config.Load(map[string]string{"PROM_MCP_URL": url})
	require.NoError(t, err)
	return cfg
}

// Connect starts the server with cfg over an in-memory transport and returns
// a client session to it.
func Connect(t *testing.T, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	ctx := t.Context()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	p, err := tools.Connect(cfg)
	require.NoError(t, err)

	ct, st := mcp.NewInMemoryTransports()
	ss, err := server.New(cfg, p, "test", logger).Connect(ctx, st, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(ctx, ct, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// Result is a tool result split into its parts.
type Result struct {
	IsError bool
	// Text is the first text block: the description or the error.
	Text string
	// Data is the content of the untrusted-data wrapper, or "" without one.
	Data string
}

// Call calls a tool and returns its result.
func Call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) Result {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	require.NotEmpty(t, res.Content)
	r := Result{IsError: res.IsError, Text: res.Content[0].(*mcp.TextContent).Text}
	if len(res.Content) > 1 {
		r.Data = unwrap(t, res.Content[1].(*mcp.TextContent).Text)
	}
	return r
}

// JSON decodes the result's data into v.
func (r Result) JSON(t *testing.T, v any) {
	t.Helper()
	require.NoError(t, json.Unmarshal([]byte(r.Data), v), r.Data)
}

func unwrap(t *testing.T, text string) string {
	t.Helper()
	_, rest, ok := strings.Cut(text, "\n\n<untrusted-user-data-")
	require.True(t, ok, text)
	tag, rest, ok := strings.Cut(rest, ">\n")
	require.True(t, ok, text)
	data, _, ok := strings.Cut(rest, "\n</untrusted-user-data-"+tag+">")
	require.True(t, ok, text)
	return data
}
