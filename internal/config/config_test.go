package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	const url = "http://prometheus:9090"
	cases := []struct {
		name    string
		env     map[string]string
		check   func(t *testing.T, cfg Config)
		wantErr string
	}{
		{
			name: "defaults",
			env:  map[string]string{"PROM_MCP_URL": url},
			check: func(t *testing.T, cfg Config) {
				assert.Equal(t, TransportStdio, cfg.Transport)
				assert.Equal(t, "127.0.0.1:3000", cfg.HTTPAddr())
				assert.Equal(t, 1000, cfg.MaxResults)
				assert.Equal(t, int64(16<<20), cfg.MaxResponseBytes)
				assert.Equal(t, 30*time.Second, cfg.Timeout)
			},
		},
		{
			name: "overrides and empty values",
			env: map[string]string{
				"PROM_MCP_URL": url, "PROM_MCP_TRANSPORT": "http", "PROM_MCP_HTTP_PORT": "",
				"PROM_MCP_DISABLED_TOOLS": " query, metadata ,", "PROM_MCP_TIMEOUT_MS": "5000",
			},
			check: func(t *testing.T, cfg Config) {
				assert.Equal(t, TransportHTTP, cfg.Transport)
				assert.Equal(t, 3000, cfg.HTTPPort)
				assert.Equal(t, []string{"query", "metadata"}, cfg.DisabledTools)
				assert.Equal(t, 5*time.Second, cfg.Timeout)
			},
		},
		{
			name:    "missing URL",
			env:     map[string]string{},
			wantErr: `"PROM_MCP_URL" should not be empty`,
		},
		{
			name:    "URL without a scheme",
			env:     map[string]string{"PROM_MCP_URL": "prometheus:9090"},
			wantErr: "PROM_MCP_URL must be an http or https URL",
		},
		{
			name:    "non-loopback host",
			env:     map[string]string{"PROM_MCP_URL": url, "PROM_MCP_TRANSPORT": "http", "PROM_MCP_HTTP_HOST": "0.0.0.0"},
			wantErr: "PROM_MCP_DANGEROUS_HOST_BINDING",
		},
		{
			name: "non-loopback host allowed",
			env: map[string]string{"PROM_MCP_URL": url, "PROM_MCP_TRANSPORT": "http", "PROM_MCP_HTTP_HOST": "0.0.0.0",
				"PROM_MCP_DANGEROUS_HOST_BINDING": "true"},
			check: func(t *testing.T, cfg Config) { assert.Equal(t, "0.0.0.0:3000", cfg.HTTPAddr()) },
		},
		{
			name:    "invalid values",
			env:     map[string]string{"PROM_MCP_URL": url, "PROM_MCP_TIMEOUT_MS": "30s"},
			wantErr: `parse error on field "Timeout"`,
		},
		{
			name:    "rules",
			env:     map[string]string{"PROM_MCP_URL": url, "PROM_MCP_TRANSPORT": "sse", "PROM_MCP_HTTP_PORT": "70000"},
			wantErr: "PROM_MCP_TRANSPORT must be \"stdio\" or \"http\"\nPROM_MCP_HTTP_PORT must be between 0 and 65535",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := Load(tc.env)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			tc.check(t, cfg)
		})
	}
}

func TestLoadHidesURL(t *testing.T) {
	const password = "hunter2"
	_, err := Load(map[string]string{"PROM_MCP_URL": "ftp://user:" + password + "@prometheus:9090/%zz"})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), password)
}
