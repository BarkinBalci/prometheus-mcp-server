// Package metadata holds the tools that describe what Prometheus stores and
// scrapes.
package metadata

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

type listMetricsArgs struct {
	tools.MatchArgs
	tools.LimitArgs
	Pattern string `json:"pattern,omitempty" jsonschema:"Regular expression to find anywhere in the metric name, such as http.*duration"`
}

type metric struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	Help string `json:"help,omitempty"`
}

// ListMetrics returns the list-metrics tool.
func ListMetrics(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[listMetricsArgs]{
		Name:          "list-metrics",
		OperationType: tools.OperationMetadata,
		Description:   "Lists metric names with their type and help text",
		Execute: func(ctx context.Context, a listMetricsArgs) (*mcp.CallToolResult, error) {
			pattern, err := regexp.Compile(a.Pattern)
			if err != nil {
				return nil, tools.InvalidArgument("pattern is not a valid regular expression: %v", err)
			}
			start, end, err := a.Range()
			if err != nil {
				return nil, err
			}
			names, _, _, err := p.LabelValues(ctx, model.MetricNameLabel, a.Matches(), start, end)
			if err != nil {
				return nil, err
			}
			names = slices.DeleteFunc(names, func(n model.LabelValue) bool { return !pattern.MatchString(string(n)) })
			described, err := p.Metadata(ctx, "", "")
			if err != nil {
				return nil, err
			}
			metrics := make([]metric, len(names))
			for i, n := range names {
				metrics[i] = describe(string(n), described)
			}
			return tools.List("metrics", metrics, p.Limit(a.Limit, tools.DefaultLimit))
		},
	})
}

// describe looks up name, or the histogram or summary it is a series of.
func describe(name string, described map[string][]v1.Metadata) metric {
	m := metric{Name: name}
	for _, suffix := range []string{"", "_bucket", "_sum", "_count"} {
		if family, ok := strings.CutSuffix(name, suffix); ok && len(described[family]) > 0 {
			m.Type, m.Help = string(described[family][0].Type), described[family][0].Help
			break
		}
	}
	return m
}
