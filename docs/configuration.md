# Configuration

The server reads only environment variables. A variable that is set but empty counts as unset.

## Command line

- **Flags:** `-version` prints `prometheus-mcp-server {version}` and exits. `-h` prints usage.
- **Exit codes:** 0 after a clean shutdown, `-h` or `-version`. 1 on a configuration, startup or serve error, with the message on stderr.

## Variables

| Variable | Default | Meaning |
|---|---|---|
| `PROM_MCP_URL` | required | The Prometheus base URL, such as `https://prometheus.example.com/prefix`. Credentials in it (`https://user:password@…`) are sent as basic auth |
| `PROM_MCP_TRANSPORT` | `stdio` | `stdio` or `http` |
| `PROM_MCP_HTTP_HOST` | `127.0.0.1` | Listen address for `http` |
| `PROM_MCP_HTTP_PORT` | `3000` | Listen port for `http`; `0` picks a free one |
| `PROM_MCP_DANGEROUS_HOST_BINDING` | `false` | Allow a non-loopback `PROM_MCP_HTTP_HOST` |
| `PROM_MCP_HTTP_BODY_LIMIT` | `102400` | Largest request body in bytes |
| `PROM_MCP_IDLE_TIMEOUT_MS` | `600000` | Closes an HTTP session after this long without requests |
| `PROM_MCP_DISABLED_TOOLS` | | Comma-separated tool names or operation types (`read`, `metadata`) to leave out |
| `PROM_MCP_MAX_RESULTS` | `1000` | Most items a tool returns; caps `limit` |
| `PROM_MCP_MAX_RESPONSE_BYTES` | `16777216` | Largest Prometheus response the server reads |
| `PROM_MCP_TIMEOUT_MS` | `30000` | Evaluation timeout sent with every query |

The server reports every invalid variable at once and exits with 1.

## Logging

- JSON to stderr, one line per tool call: `tool` and `duration_ms`, plus `error_type` on failure.
- Arguments, results, error messages and the Prometheus URL are never logged.
