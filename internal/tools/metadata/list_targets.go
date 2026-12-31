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

type listTargetsArgs struct {
	tools.LimitArgs
	Job    string `json:"job,omitempty" jsonschema:"Only targets of this job"`
	Health string `json:"health,omitempty" jsonschema:"Only targets in this state"`
}

type target struct {
	ScrapePool string          `json:"scrapePool"`
	Labels     model.LabelSet  `json:"labels"`
	Health     v1.HealthStatus `json:"health"`
	LastError  string          `json:"lastError,omitempty"`
	LastScrape time.Time       `json:"lastScrape"`
}

// ListTargets returns the list-targets tool.
func ListTargets(p *tools.Prometheus) tools.Tool {
	return tools.New(tools.Def[listTargetsArgs]{
		Name:          "list-targets",
		OperationType: tools.OperationMetadata,
		Description:   "Lists the active scrape targets with their health and last scrape error",
		Schema: func(s *jsonschema.Schema) {
			s.Properties["health"].Enum = []any{v1.HealthGood, v1.HealthBad, v1.HealthUnknown}
		},
		Execute: func(ctx context.Context, a listTargetsArgs) (*mcp.CallToolResult, error) {
			res, err := p.Targets(ctx)
			if err != nil {
				return nil, err
			}
			var targets []target
			for _, t := range res.Active {
				if a.Job != "" && string(t.Labels[model.JobLabel]) != a.Job || a.Health != "" && string(t.Health) != a.Health {
					continue
				}
				targets = append(targets, target{t.ScrapePool, t.Labels, t.Health, t.LastError, t.LastScrape})
			}
			return tools.List("active targets", targets, p.Limit(a.Limit, tools.DefaultLimit))
		},
	})
}
