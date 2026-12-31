<div align="center">

# prometheus-mcp-server

<p>A read-only <a href="https://modelcontextprotocol.io">MCP</a> server for <a href="https://prometheus.io">Prometheus</a>.</p>

[![CI](https://github.com/BarkinBalci/prometheus-mcp-server/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/BarkinBalci/prometheus-mcp-server/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/BarkinBalci/prometheus-mcp-server)](https://github.com/BarkinBalci/prometheus-mcp-server/releases) [![Go version](https://img.shields.io/github/go-mod/go-version/BarkinBalci/prometheus-mcp-server)](go.mod) [![License](https://img.shields.io/github/license/BarkinBalci/prometheus-mcp-server)](LICENSE)

</div>

## Features

- Read-only by construction: only seven query and metadata endpoints can be requested
- A timeout on every query, and limits on series, points and response size
- Built on Prometheus's own Go client
- stdio or streamable HTTP, as a single static binary or a container image

## Tools

| Tool | Does |
|---|---|
| `query` | Evaluates a PromQL expression at one instant |
| `query-range` | Evaluates a PromQL expression over a time range |
| `list-metrics` | Lists metric names with their type and help text |
| `list-labels` | Lists label names |
| `label-values` | Lists the values of a label |
| `list-targets` | Lists the active scrape targets with their health |
| `list-alerts` | Lists the pending and firing alerts |

Arguments and output are in [docs/tools.md](docs/tools.md).

## Quickstart

### Binary

Download an archive for your platform from
[Releases](https://github.com/BarkinBalci/prometheus-mcp-server/releases), check it against
`checksums.txt`, then:

```sh
PROM_MCP_URL=http://localhost:9090 prometheus-mcp-server
```

That serves MCP over stdio. For an MCP client that starts the server itself:

```json
{
  "mcpServers": {
    "prometheus": {
      "command": "prometheus-mcp-server",
      "env": { "PROM_MCP_URL": "http://localhost:9090" }
    }
  }
}
```

### Docker

The image serves streamable HTTP at `/mcp` on port 3000:

```sh
docker run --rm -p 127.0.0.1:3000:3000 \
  -e PROM_MCP_URL \
  -e PROM_MCP_HTTP_HOST=0.0.0.0 -e PROM_MCP_DANGEROUS_HOST_BINDING=true \
  ghcr.io/barkinbalci/prometheus-mcp-server:latest
```

As a Kubernetes sidecar, it can keep the default `127.0.0.1` binding. See [deployment.md](docs/deployment.md).

## Limitations

- One Prometheus, set at startup.
- Basic auth through the URL is the only authentication.
- No recording or alerting rule definitions, exemplars, configuration or TSDB status.

## Documentation

**Using**

- [Tools](docs/tools.md): every tool's arguments and output
- [Configuration](docs/configuration.md): environment variables and defaults
- [Deployment](docs/deployment.md): Docker, Kubernetes and MCP clients

**Contributing**

- [Contributing](CONTRIBUTING.md): local development and tests
- [Design](docs/design.md): design decisions
- [Architecture](docs/architecture.md): how the code is organised
- [Releasing](docs/releasing.md): cutting a release

## License

[MIT](LICENSE)
