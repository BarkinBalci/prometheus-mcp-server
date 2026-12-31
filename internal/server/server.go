// Package server builds the MCP server, registers the tools the
// configuration allows, and serves it over streamable HTTP.
package server

import (
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/config"
	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools/metadata"
	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools/read"
)

// Name is the server name reported to MCP clients.
const Name = "prometheus-mcp-server"

// callGrace is how long a tool call may run past PROM_MCP_TIMEOUT_MS, so
// Prometheus's own timeout error arrives before the client context gives up.
const callGrace = 5 * time.Second

// AllTools returns every tool.
func AllTools(p *tools.Prometheus) []tools.Tool {
	return []tools.Tool{
		read.Query(p),
		read.QueryRange(p),
		metadata.ListMetrics(p),
		metadata.ListLabels(p),
		metadata.LabelValues(p),
		metadata.ListTargets(p),
		metadata.ListAlerts(p),
	}
}

// New returns an MCP server with every tool that PROM_MCP_DISABLED_TOOLS
// doesn't name, by tool name or operation type.
func New(cfg config.Config, p *tools.Prometheus, version string, logger *slog.Logger) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: Name, Version: version}, &mcp.ServerOptions{
		Instructions: "Read-only access to a Prometheus server. Use list-metrics and label-values to find metric names and labels before writing PromQL.",
	})
	opts := tools.RegisterOptions{Logger: logger, Timeout: cfg.Timeout + callGrace}
	for _, t := range AllTools(p) {
		if disabled(cfg.DisabledTools, t) {
			logger.Debug("tool disabled", slog.String("tool", t.Name))
			continue
		}
		t.Register(s, opts)
	}
	return s
}

func disabled(list []string, t tools.Tool) bool {
	return slices.ContainsFunc(list, func(item string) bool {
		return item == t.Name || item == string(t.OperationType)
	})
}

// Handler serves s over streamable HTTP at /mcp.
func Handler(s *mcp.Server, cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{
		SessionTimeout:      cfg.IdleTimeout,
		MaxRequestBodyBytes: cfg.HTTPBodyLimit,
	}))
	return rejectRebinding(http.NewCrossOriginProtection().Handler(mux))
}

// rejectRebinding refuses browser requests whose Host isn't loopback, which is
// what a DNS rebinding page sends. MCP clients send neither header.
func rejectRebinding(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		browser := r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != ""
		if browser && !loopbackHost(r.Host) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loopbackHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.Trim(hostport, "[]")
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
