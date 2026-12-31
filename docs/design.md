# Design decisions

Design decisions behind prometheus-mcp-server, and why. For the tools, see [tools.md](tools.md). For how the code is organised, see [architecture.md](architecture.md).

## Scope

- It is read-only. It has no tool for the admin, lifecycle or configuration endpoints, not even behind a flag.
- It covers finding metrics, querying them, and checking targets and alerts.
- It uses Prometheus's own Go client, `client_golang/api`, rather than its own HTTP code. The integration tests run on the last 2.x release, an early 3.x and the latest.

## Safety

- The HTTP transport refuses any path outside a fixed list of read endpoints, and any other host, so a redirect can't lead a request elsewhere. A lint rule also forbids the client's admin methods.
- Data from Prometheus is returned inside an untrusted-data wrapper, so a client can tell it apart from instructions.
- The HTTP transport for MCP clients refuses a non-loopback address unless `PROM_MCP_DANGEROUS_HOST_BINDING=true`, and limits request bodies to 100 KiB. It rejects cross-origin browser requests, and browser requests whose `Host` isn't loopback, which is what a DNS rebinding page sends. MCP clients aren't browsers and aren't affected.

## Load on Prometheus

- Every query carries `timeout`, so Prometheus stops evaluating it. A tool call gives up 5 seconds later.
- At most 5 requests run at once.
- A range query returns at most 1000 points per series, and about 60 by default.
- Metadata lookups cover the last hour by default. Without a range, Prometheus reads the label index of every block it keeps.
- `limit` is sent to Prometheus as one more than the caller asked for, which shows whether there are more. Versions without the parameter return everything, and the server cuts it.
- `list-targets` asks for active targets only. With Kubernetes service discovery, the dropped targets can be tens of times larger than the active ones.
