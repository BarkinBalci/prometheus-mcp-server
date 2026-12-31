package read

import (
	"context"
	"math"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

const (
	defaultRangeLimit = 20
	defaultPoints     = 60
	maxPoints         = 1000
)

type queryRangeArgs struct {
	tools.RangeArgs
	tools.LimitArgs
	Query string `json:"query" jsonschema:"PromQL expression"`
	Step  string `json:"step,omitempty" jsonschema:"Time between points, such as 30s, 5m or 1h. Defaults to a step that gives about 60 points."`
}

// QueryRange returns the query-range tool.
func QueryRange(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[queryRangeArgs]{
		Name:          "query-range",
		OperationType: tools.OperationRead,
		Description:   "Evaluates a PromQL expression over a time range",
		Execute: func(ctx context.Context, a queryRangeArgs) (*mcp.CallToolResult, error) {
			start, end, err := a.Range()
			if err != nil {
				return nil, err
			}
			step, err := parseStep(a.Step, end.Sub(start))
			if err != nil {
				return nil, err
			}
			limit := p.Limit(a.Limit, defaultRangeLimit)
			value, warnings, infos, err := p.QueryRange(ctx, a.Query, v1.Range{Start: start, End: end, Step: step},
				v1.WithTimeout(p.Timeout()), tools.FetchLimit(limit))
			if err != nil {
				return nil, err
			}
			return result(value, limit, " at a step of "+model.Duration(step).String(), append(warnings, infos...))
		},
	})
}

func parseStep(value string, window time.Duration) (time.Duration, error) {
	if value == "" {
		return wholeSeconds(window / defaultPoints), nil
	}
	step, err := model.ParseDuration(value)
	if err != nil || step <= 0 {
		return 0, tools.InvalidArgument("step must be a positive duration, such as 30s, 5m or 1h")
	}
	if window/time.Duration(step) > maxPoints {
		return 0, tools.InvalidArgument("step gives more than %d points per series; use %s or longer", maxPoints,
			model.Duration(wholeSeconds(window/maxPoints)))
	}
	return time.Duration(step), nil
}

// wholeSeconds rounds d up to a second.
func wholeSeconds(d time.Duration) time.Duration {
	return max(time.Duration(math.Ceil(d.Seconds())), 1) * time.Second
}
