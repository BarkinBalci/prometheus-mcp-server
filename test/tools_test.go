//go:build integration

package test

import (
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/BarkinBalci/prometheus-mcp-server/test/support"
)

var allTools = []string{"label-values", "list-alerts", "list-labels", "list-metrics", "list-targets", "query", "query-range"}

type series struct {
	Metric map[string]string
	Value  [2]any
	Values [][2]any
}

type queryData struct {
	ResultType string
	Result     []series
}

// TestTools runs every case against every version in support.Versions, one
// container per version, versions in parallel.
func TestTools(t *testing.T) {
	for _, version := range support.Versions {
		t.Run(version, func(t *testing.T) {
			t.Parallel()
			cfg := support.Config(t, support.StartPrometheus(t, version))
			cs := support.Connect(t, cfg)

			t.Run("ListTools", func(t *testing.T) {
				res, err := cs.ListTools(t.Context(), nil)
				require.NoError(t, err)
				for _, tool := range res.Tools {
					assert.True(t, tool.Annotations.ReadOnlyHint, tool.Name)
					assert.False(t, *tool.Annotations.DestructiveHint, tool.Name)
				}
				assert.Equal(t, allTools, names(res.Tools))
			})

			t.Run("DisabledTools", func(t *testing.T) {
				cfg := cfg
				cfg.DisabledTools = []string{"metadata", "query"}
				res, err := support.Connect(t, cfg).ListTools(t.Context(), nil)
				require.NoError(t, err)
				assert.Equal(t, []string{"query-range"}, names(res.Tools))
			})

			t.Run("Query", func(t *testing.T) {
				r := support.Call(t, cs, "query", map[string]any{"query": "sort_desc(shop_orders)"})
				require.False(t, r.IsError, r.Text)
				assert.Equal(t, "The query returned 3 series.", r.Text)
				var got queryData
				r.JSON(t, &got)
				assert.Equal(t, "vector", got.ResultType)
				assert.Equal(t, "30", got.Result[0].Value[1])
				assert.Equal(t, map[string]string{"__name__": "shop_orders", "status": "paid"}, got.Result[0].Metric)

				r = support.Call(t, cs, "query", map[string]any{"query": "sort_desc(shop_orders)", "limit": 2})
				assert.Equal(t, "The query returned more than 2 series. Returning the first 2.", r.Text)
				r.JSON(t, &got)
				require.Len(t, got.Result, 2)
				assert.Equal(t, "20", got.Result[1].Value[1])

				r = support.Call(t, cs, "query", map[string]any{"query": "scalar(vector(1))"})
				assert.Equal(t, "The query returned a scalar.", r.Text)

				r = support.Call(t, cs, "query", map[string]any{"query": "shop_orders", "time": "now-1d"})
				assert.Equal(t, "The query returned 0 series.", r.Text)
				assert.JSONEq(t, `{"resultType":"vector","result":[]}`, r.Data)
			})

			t.Run("QueryRange", func(t *testing.T) {
				r := support.Call(t, cs, "query-range", map[string]any{"query": "vector(1)", "start": "2026-01-02T03:00:00Z", "end": "1767323400"})
				require.False(t, r.IsError, r.Text)
				assert.Equal(t, "The query returned 1 series at a step of 10s.", r.Text)
				var got queryData
				r.JSON(t, &got)
				assert.Equal(t, "matrix", got.ResultType)
				assert.Len(t, got.Result[0].Values, 61)
			})

			t.Run("ListMetrics", func(t *testing.T) {
				r := support.Call(t, cs, "list-metrics", map[string]any{"pattern": "^shop_|query_duration_seconds_sum|http_request_duration_seconds_bucket"})
				require.False(t, r.IsError, r.Text)
				var got []struct{ Name, Type, Help string }
				r.JSON(t, &got)
				require.NotEmpty(t, got)
				byName := map[string]string{}
				for _, m := range got {
					byName[m.Name] = m.Type
				}
				assert.Contains(t, byName, "shop_orders")
				assert.Equal(t, "histogram", byName["prometheus_http_request_duration_seconds_bucket"])
				assert.Equal(t, "summary", byName["prometheus_engine_query_duration_seconds_sum"])

				r = support.Call(t, cs, "list-metrics", map[string]any{"match": `{job="broken"}`, "limit": 1})
				assert.Regexp(t, `^Found \d+ metrics\. Returning the first 1\.$`, r.Text)
			})

			t.Run("ListLabels", func(t *testing.T) {
				r := support.Call(t, cs, "list-labels", map[string]any{"match": "shop_orders"})
				require.False(t, r.IsError, r.Text)
				assert.JSONEq(t, `["__name__","status"]`, r.Data)
			})

			t.Run("LabelValues", func(t *testing.T) {
				r := support.Call(t, cs, "label-values", map[string]any{"label": "status", "match": "shop_orders"})
				assert.Equal(t, "Found 3 values.", r.Text)
				assert.JSONEq(t, `["new","paid","sent"]`, r.Data)

				r = support.Call(t, cs, "label-values", map[string]any{"label": "status", "match": "shop_orders", "limit": 1})
				assert.Equal(t, "Found more than 1 values. Returning the first 1.", r.Text)
				assert.JSONEq(t, `["new"]`, r.Data)
			})

			t.Run("ListTargets", func(t *testing.T) {
				r := support.Call(t, cs, "list-targets", map[string]any{"health": "down"})
				require.False(t, r.IsError, r.Text)
				assert.Equal(t, "Found 1 active targets.", r.Text)
				var got []struct {
					Labels    map[string]string
					LastError string
				}
				r.JSON(t, &got)
				assert.Equal(t, "broken", got[0].Labels["job"])
				assert.Contains(t, got[0].LastError, "connection refused")

				r = support.Call(t, cs, "list-targets", map[string]any{"job": "nope"})
				assert.Equal(t, "Found 0 active targets.", r.Text)
			})

			t.Run("ListAlerts", func(t *testing.T) {
				r := support.Call(t, cs, "list-alerts", nil)
				assert.Equal(t, "Found 2 alerts.", r.Text)

				r = support.Call(t, cs, "list-alerts", map[string]any{"state": "firing"})
				require.False(t, r.IsError, r.Text)
				var got []struct{ Labels, Annotations map[string]string }
				r.JSON(t, &got)
				require.Len(t, got, 1)
				assert.Equal(t, "ShopBusy", got[0].Labels["alertname"])
				assert.Equal(t, "Many orders", got[0].Annotations["summary"])
			})

			t.Run("Errors", func(t *testing.T) {
				cases := []struct {
					name, tool string
					args       map[string]any
					want       string
				}{
					{"PromQL syntax", "query", map[string]any{"query": "sum("}, "Error running query: bad_data: "},
					{"time", "query", map[string]any{"query": "up", "time": "yesterday"}, "time must be RFC 3339"},
					{"empty range", "query-range", map[string]any{"query": "up", "start": "now"}, "start must be before end"},
					{"too many points", "query-range", map[string]any{"query": "up", "start": "now-1d", "step": "1s"}, "use 1m27s or longer"},
					{"pattern", "list-metrics", map[string]any{"pattern": "("}, "pattern is not a valid regular expression"},
					{"label", "label-values", map[string]any{"label": "../query"}, "label is not a valid label name"},
				}
				for _, tc := range cases {
					t.Run(tc.name, func(t *testing.T) {
						r := support.Call(t, cs, tc.tool, tc.args)
						assert.True(t, r.IsError)
						assert.Contains(t, r.Text, tc.want)
					})
				}
			})

			t.Run("ConfiguredLimits", func(t *testing.T) {
				cfg := cfg
				cfg.MaxResults = 1
				r := support.Call(t, support.Connect(t, cfg), "query", map[string]any{"query": "shop_orders", "limit": 50})
				assert.Equal(t, "The query returned more than 1 series. Returning the first 1.", r.Text)

				cfg.MaxResponseBytes = 100
				r = support.Call(t, support.Connect(t, cfg), "list-metrics", nil)
				assert.True(t, r.IsError)
				assert.Contains(t, r.Text, "the response is larger than 100 bytes")
			})
		})
	}
}

// TestQueryTimeout checks that Prometheus itself is told when to give up. The
// error type depends on which part of the evaluation notices.
func TestQueryTimeout(t *testing.T) {
	cfg := support.Config(t, support.StartPrometheus(t, support.Versions[len(support.Versions)-1]))
	cfg.Timeout = time.Millisecond
	r := support.Call(t, support.Connect(t, cfg), "query", map[string]any{"query": `count_over_time((sum by (le) ({__name__=~".+"}))[1h:10ms])`})
	assert.True(t, r.IsError)
	assert.Regexp(t, "^Error running query: (timeout|execution): ", r.Text)
}

func names(list []*mcp.Tool) []string {
	var out []string
	for _, tool := range list {
		out = append(out, tool.Name)
	}
	slices.Sort(out)
	return out
}
