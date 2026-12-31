// Package read holds the tools that evaluate PromQL.
package read

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

type queryArgs struct {
	tools.LimitArgs
	Query string `json:"query" jsonschema:"PromQL expression"`
	Time  string `json:"time,omitempty" jsonschema:"When to evaluate it: RFC 3339, Unix seconds, now, or now-<duration> such as now-6h. Defaults to now."`
}

// Query returns the query tool.
func Query(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[queryArgs]{
		Name:          "query",
		OperationType: tools.OperationRead,
		Description:   "Evaluates a PromQL expression at one instant",
		Execute: func(ctx context.Context, a queryArgs) (*mcp.CallToolResult, error) {
			ts, err := tools.ParseTime("time", a.Time)
			if err != nil {
				return nil, err
			}
			limit := p.Limit(a.Limit, tools.DefaultLimit)
			value, warnings, infos, err := p.Query(ctx, a.Query, ts, v1.WithTimeout(p.Timeout()), tools.FetchLimit(limit))
			if err != nil {
				return nil, err
			}
			return result(value, limit, "", append(warnings, infos...))
		},
	})
}

type queryResult struct {
	ResultType string      `json:"resultType"`
	Result     model.Value `json:"result"`
	Warnings   []string    `json:"warnings,omitempty"`
}

// result returns value cut to limit series. detail is added to the description.
func result(value model.Value, limit int, detail string, warnings []string) (*mcp.CallToolResult, error) {
	n := 1
	switch v := value.(type) {
	case model.Vector:
		n, value = len(v), v[:min(len(v), limit)]
	case model.Matrix:
		n, value = len(v), v[:min(len(v), limit)]
	}
	text := fmt.Sprintf("The query returned %d series%s.", n, detail)
	switch t := value.Type(); {
	case t == model.ValScalar || t == model.ValString:
		text = fmt.Sprintf("The query returned a %s%s.", t, detail)
	case n > limit:
		text = fmt.Sprintf("The query returned more than %d series%s. Returning the first %d.", limit, detail, limit)
	}
	return tools.Untrusted(text, queryResult{ResultType: value.Type().String(), Result: value, Warnings: warnings})
}
