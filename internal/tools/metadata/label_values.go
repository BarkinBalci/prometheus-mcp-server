package metadata

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/prometheus/common/model"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

type labelValuesArgs struct {
	tools.MatchArgs
	tools.LimitArgs
	Label string `json:"label" jsonschema:"Label name"`
}

// LabelValues returns the label-values tool.
func LabelValues(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[labelValuesArgs]{
		Name:          "label-values",
		OperationType: tools.OperationMetadata,
		Description:   "Lists the values of a label",
		Execute: func(ctx context.Context, a labelValuesArgs) (*mcp.CallToolResult, error) {
			if !model.LegacyValidation.IsValidLabelName(a.Label) {
				return nil, tools.InvalidArgument("label is not a valid label name")
			}
			start, end, err := a.Range()
			if err != nil {
				return nil, err
			}
			limit := p.Limit(a.Limit, tools.DefaultLimit)
			values, _, _, err := p.LabelValues(ctx, a.Label, a.Matches(), start, end, tools.FetchLimit(limit))
			if err != nil {
				return nil, err
			}
			return tools.LimitedList("values", values, limit)
		},
	})
}
