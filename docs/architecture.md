# Architecture

How the code is organised and the conventions it follows. For the design decisions, see [design.md](design.md).

## Layout

```
cmd/prometheus-mcp-server/   main, run(): flags, wiring and transports
internal/
  config/                    PROM_MCP_* environment variables (caarlos0/env struct tags)
  server/                    the MCP server, the tool list, the HTTP handler
  tools/                     the tool base, the Prometheus client, arguments and result formatting
    read/                    tools with operation type "read": one file per tool
    metadata/                tools with operation type "metadata": one file per tool
test/                        integration tests (build tag integration)
  support/                   containers, the in-memory MCP client
  fixtures/                  the Prometheus configuration and rules
tools/go.mod                 dev tools, run with go tool -modfile=tools/go.mod
```

### Dependency direction

```
cmd → server → tools/read, tools/metadata → tools → config
```

- `tools` imports no other internal package except `config`.
- A tool file imports only `tools` and libraries.

## Tools

A tool is a `tools.Def[In]` passed to `tools.New`:

- `Name` and `OperationType` (`read` or `metadata`).
- `In`, the argument struct. Its input schema is inferred from the struct and its `jsonschema` tags. Embed `tools.RangeArgs`, `MatchArgs` and `LimitArgs` for the shared arguments.
- `Schema`, an optional function that adjusts the inferred schema, such as adding an enum.
- `Execute`, which returns a result or an error. `tools.List` and `LimitedList` return a list, and `tools.Untrusted` any other data. An error becomes `Error running <tool>: <message>`.

`Tool.Register` adds the call timeout and one log line per call.

To add a tool, write its file in `read/` or `metadata/`, add it to `server.AllTools`, add a case to `test/tools_test.go`, and document it in [tools.md](tools.md).

## Rules

1. **Only `tools.Prometheus` sends requests.** Its transport applies the endpoint allowlist and the response size limit.
2. **Nothing secret in logs.** Logs carry the tool, the duration and an error type. `PROM_MCP_URL` is never logged or returned.
3. **No globals** beyond `main.version` and read-only lookup tables.
4. **stdout is the stdio transport.** Logs go to stderr as JSON.

## Wiring and lifecycle

- `main` calls `run`, which loads the configuration, creates the client, builds the server and serves stdio or HTTP until SIGINT or SIGTERM.
- Startup sends nothing to Prometheus. A tool call reports one that is down.
- HTTP shutdown is `http.Server.Shutdown` under a 10 s timeout, then `Close`.

## Testing

- **Unit tests** cover code that needs no Prometheus.
- **Integration tests** in `test/` run every case against every version in `support.Versions`, one container each, in parallel.

## Tooling

- Dev tools and their versions are listed in `tools/go.mod` as `tool` directives. Run them with `go tool -modfile=tools/go.mod <tool>`. The main `go.mod` lists only runtime and test dependencies.
- CI runs `task check`, so a new check goes into `Taskfile.yml` only.
