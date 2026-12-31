package metadata

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

type listLabelsArgs struct {
	tools.MatchArgs
	tools.LimitArgs
}

// ListLabels returns the list-labels tool.
func ListLabels(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[listLabelsArgs]{
		Name:          "list-labels",
		OperationType: tools.OperationMetadata,
		Description:   "Lists the label names used by some or all series",
		Execute: func(ctx context.Context, a listLabelsArgs) (*mcp.CallToolResult, error) {
			start, end, err := a.Range()
			if err != nil {
				return nil, err
			}
			limit := p.Limit(a.Limit, tools.DefaultLimit)
			names, _, _, err := p.LabelNames(ctx, a.Matches(), start, end, tools.FetchLimit(limit))
			if err != nil {
				return nil, err
			}
			return tools.LimitedList("labels", names, limit)
		},
	})
}
