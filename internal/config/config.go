// Package config reads the server's PROM_MCP_* environment variables
// (docs/configuration.md).
package config

import (
	"errors"
	"net"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// Transport is how MCP clients reach the server.
type Transport string

// Transports.
const (
	TransportStdio Transport = "stdio"
	TransportHTTP  Transport = "http"
)

// Config is the server configuration. URL can hold credentials and is never
// logged. Durations are read as milliseconds.
type Config struct {
	URL                  string        `env:"PROM_MCP_URL,notEmpty"`
	Transport            Transport     `env:"PROM_MCP_TRANSPORT" envDefault:"stdio"`
	HTTPHost             string        `env:"PROM_MCP_HTTP_HOST" envDefault:"127.0.0.1"`
	HTTPPort             int           `env:"PROM_MCP_HTTP_PORT" envDefault:"3000"`
	HTTPBodyLimit        int64         `env:"PROM_MCP_HTTP_BODY_LIMIT" envDefault:"102400"`
	DangerousHostBinding bool          `env:"PROM_MCP_DANGEROUS_HOST_BINDING" envDefault:"false"`
	IdleTimeout          time.Duration `env:"PROM_MCP_IDLE_TIMEOUT_MS" envDefault:"600000"`
	DisabledTools        []string      `env:"PROM_MCP_DISABLED_TOOLS"`
	MaxResults           int           `env:"PROM_MCP_MAX_RESULTS" envDefault:"1000"`
	MaxResponseBytes     int64         `env:"PROM_MCP_MAX_RESPONSE_BYTES" envDefault:"16777216"`
	Timeout              time.Duration `env:"PROM_MCP_TIMEOUT_MS" envDefault:"30000"`
}

// Load reads the configuration from environ, applying defaults to unset or
// empty variables. It reports every variable that fails to parse, or else
// every rule the values break.
func Load(environ map[string]string) (Config, error) {
	cfg, err := env.ParseAsWithOptions[Config](env.Options{
		Environment: environ,
		FuncMap:     map[reflect.Type]env.ParserFunc{reflect.TypeFor[time.Duration](): parseMillis},
	})
	if err != nil {
		return cfg, err
	}
	cfg.DisabledTools = slices.DeleteFunc(cfg.DisabledTools, func(s string) bool { return s == "" })
	for i, t := range cfg.DisabledTools {
		cfg.DisabledTools[i] = strings.TrimSpace(t)
	}

	var errs []error
	if u, err := url.Parse(cfg.URL); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		// url.Parse's message quotes the URL.
		errs = append(errs, errors.New("PROM_MCP_URL must be an http or https URL"))
	}
	if cfg.Transport != TransportStdio && cfg.Transport != TransportHTTP {
		errs = append(errs, errors.New(`PROM_MCP_TRANSPORT must be "stdio" or "http"`))
	}
	if cfg.HTTPPort < 0 || cfg.HTTPPort > 65535 {
		errs = append(errs, errors.New("PROM_MCP_HTTP_PORT must be between 0 and 65535"))
	}
	if cfg.Timeout <= 0 || cfg.MaxResults <= 0 || cfg.MaxResponseBytes <= 0 {
		errs = append(errs, errors.New("PROM_MCP_TIMEOUT_MS, PROM_MCP_MAX_RESULTS and PROM_MCP_MAX_RESPONSE_BYTES must be positive"))
	}
	if cfg.Transport == TransportHTTP && !cfg.DangerousHostBinding && !isLoopback(cfg.HTTPHost) {
		errs = append(errs, errors.New("PROM_MCP_HTTP_HOST must be a loopback address unless PROM_MCP_DANGEROUS_HOST_BINDING=true"))
	}
	return cfg, errors.Join(errs...)
}

func parseMillis(v string) (any, error) {
	ms, err := strconv.ParseInt(v, 10, 64)
	return time.Duration(ms) * time.Millisecond, err
}

// HTTPAddr is the address the HTTP transport listens on.
func (c Config) HTTPAddr() string {
	return net.JoinHostPort(c.HTTPHost, strconv.Itoa(c.HTTPPort))
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
