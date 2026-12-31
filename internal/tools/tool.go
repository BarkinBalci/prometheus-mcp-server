// Package tools is the base every MCP tool is built on.
package tools

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
)

// OperationType is what a tool reads.
type OperationType string

// Operation types.
const (
	OperationRead     OperationType = "read"
	OperationMetadata OperationType = "metadata"
)

// Def describes a tool with arguments of type In.
type Def[In any] struct {
	Name          string
	OperationType OperationType
	Description   string
	// Schema, if set, adjusts the input schema inferred from In.
	Schema  func(*jsonschema.Schema)
	Execute func(ctx context.Context, in In) (*mcp.CallToolResult, error)
}

// Tool is a tool's metadata plus the function that registers it.
type Tool struct {
	Name          string
	OperationType OperationType
	register      func(s *mcp.Server, opts RegisterOptions)
}

// RegisterOptions are what every registered tool shares.
type RegisterOptions struct {
	Logger *slog.Logger
	// Timeout bounds a whole tool call, on top of the query timeout sent to Prometheus.
	Timeout time.Duration
}

// Register adds the tool to s.
func (t Tool) Register(s *mcp.Server, opts RegisterOptions) {
	t.register(s, opts)
}

// New builds a Tool from its definition.
func New[In any](d Def[In]) Tool {
	return Tool{
		Name:          d.Name,
		OperationType: d.OperationType,
		register: func(s *mcp.Server, opts RegisterOptions) {
			schema, err := jsonschema.For[In](nil)
			if err != nil {
				panic(fmt.Sprintf("tool %s: %v", d.Name, err))
			}
			if d.Schema != nil {
				d.Schema(schema)
			}
			tool := &mcp.Tool{
				Name:        d.Name,
				Description: d.Description,
				InputSchema: schema,
				Annotations: &mcp.ToolAnnotations{Title: d.Name, ReadOnlyHint: true, DestructiveHint: new(false), OpenWorldHint: new(true)},
			}
			mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
				ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
				defer cancel()
				start := time.Now()
				res, err := d.Execute(ctx, in)
				logCall(ctx, opts.Logger, d.Name, time.Since(start), err)
				if err != nil {
					return errorResult(d.Name, err), nil, nil
				}
				return res, nil, nil
			})
		},
	}
}

// logCall logs one line per call. Arguments and error messages are left out,
// since they can carry label values.
func logCall(ctx context.Context, logger *slog.Logger, tool string, d time.Duration, err error) {
	attrs := []slog.Attr{slog.String("tool", tool), slog.Int64("duration_ms", d.Milliseconds())}
	if err == nil {
		logger.LogAttrs(ctx, slog.LevelInfo, "tool call", attrs...)
		return
	}
	var aerr *ArgumentError
	var perr *v1.Error
	switch {
	case errors.As(err, &aerr):
		attrs = append(attrs, slog.String("error_type", "invalid_argument"))
	case errors.As(err, &perr):
		attrs = append(attrs, slog.String("error_type", string(perr.Type)))
	case errors.Is(err, context.DeadlineExceeded):
		attrs = append(attrs, slog.String("error_type", "timeout"))
	}
	logger.LogAttrs(ctx, slog.LevelWarn, "tool call failed", attrs...)
}
