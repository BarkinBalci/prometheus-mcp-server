package metadata

import (
	"context"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	"github.com/BarkinBalci/prometheus-mcp-server/internal/tools"
)

type listAlertsArgs struct {
	tools.LimitArgs
	State string `json:"state,omitempty" jsonschema:"Only alerts in this state"`
}

// alert is v1.Alert with JSON names on every field.
type alert struct {
	ActiveAt    time.Time      `json:"activeAt"`
	Annotations model.LabelSet `json:"annotations"`
	Labels      model.LabelSet `json:"labels"`
	State       v1.AlertState  `json:"state"`
	Value       string         `json:"value"`
}

// ListAlerts returns the list-alerts tool.
func ListAlerts(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[listAlertsArgs]{
		Name:          "list-alerts",
		OperationType: tools.OperationMetadata,
		Description:   "Lists the pending and firing alerts",
		Schema: func(s *jsonschema.Schema) {
			s.Properties["state"].Enum = []any{v1.AlertStateFiring, v1.AlertStatePending}
		},
		Execute: func(ctx context.Context, a listAlertsArgs) (*mcp.CallToolResult, error) {
			res, err := p.Alerts(ctx)
			if err != nil {
				return nil, err
			}
			var alerts []alert
			for _, al := range res.Alerts {
				if a.State == "" || string(al.State) == a.State {
					alerts = append(alerts, alert(al))
				}
			}
			return tools.List("alerts", alerts, p.Limit(a.Limit, tools.DefaultLimit))
		},
	})
}
