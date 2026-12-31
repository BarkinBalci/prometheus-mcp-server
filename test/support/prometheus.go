//go:build integration

// Package support starts Prometheus containers and calls the server's tools
// for the integration tests.
package support

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/BarkinBalci/prometheus-mcp-server/test/fixtures"
)

// Versions are the prom/prometheus tags the suite runs against: the last 2.x
// release, an early 3.x and the latest.
var Versions = []string{"v2.55.1", "v3.4.2", "v3.17.0"}

// StartPrometheus starts a Prometheus with the fixtures and returns its URL
// once the rules have fired. It is cleaned up with t.
func StartPrometheus(t *testing.T, version string) string {
	t.Helper()
	ctx := t.Context()
	file := func(content, path string) testcontainers.ContainerFile {
		return testcontainers.ContainerFile{Reader: strings.NewReader(content), ContainerFilePath: path, FileMode: 0o644}
	}
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "prom/prometheus:" + version,
			ExposedPorts: []string{"9090/tcp"},
			Files: []testcontainers.ContainerFile{
				file(fixtures.Config, "/etc/prometheus/prometheus.yml"),
				file(fixtures.Rules, "/etc/prometheus/rules.yml"),
			},
			WaitingFor: wait.ForHTTP("/-/ready").WithPort("9090/tcp").WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	testcontainers.CleanupContainer(t, c)
	require.NoError(t, err)
	url, err := c.PortEndpoint(ctx, "9090/tcp", "http")
	require.NoError(t, err)

	cs := Connect(t, Config(t, url))
	require.Eventually(t, func() bool {
		r := Call(t, cs, "query", map[string]any{"query": `ALERTS{alertname="ShopSlow"} and on() up{job="broken"} == 0 and on() up{job="prometheus"} == 1`})
		return r.Text == "The query returned 1 series."
	}, time.Minute, 250*time.Millisecond)
	return url
}
