# AGENTS.md

prometheus-mcp-server is a read-only MCP server for Prometheus, written in Go.

## Commands

Tasks are in `Taskfile.yml`. Run them with `task`, or with `go tool -modfile=tools/go.mod task` if Task isn't installed.

- `task check` is what CI runs: `check-tidy`, `lint`, `test`, `test-integration` and `build`. Run it before you push.
- `task test-integration` runs the integration tests against every version in `support.Versions` in Docker.
- `go test -tags integration -run 'TestTools/v3.4.2/^Query$' ./test/` runs one case on one version.

## Where to look

- [docs/design.md](docs/design.md): the design decisions. Update it when a decision changes.
- [docs/architecture.md](docs/architecture.md): how the code is organised and the conventions it follows.
- [docs/tools.md](docs/tools.md): every tool's arguments and output.
- [CONTRIBUTING.md](CONTRIBUTING.md): local development, tests and commit messages.

## Rules

- **Zero writes.** Every request goes through `tools.Prometheus`, whose transport refuses any path outside `readEndpoints`. Never add an admin, lifecycle or configuration endpoint to it. The `forbidigo` lint rule in `.golangci.yml` backs this up; never add an exclusion to get around it.
- **Every query is bounded.** A query carries `PROM_MCP_TIMEOUT_MS`, and a tool that returns a list takes `limit`.
- **One file per tool,** in `internal/tools/read` or `internal/tools/metadata` by its operation type, listed in `server.AllTools`.
- **Every tool is covered** by `test/tools_test.go`, which runs on every version.
- Never log or return `PROM_MCP_URL`, and never log arguments or results.
- Comments and docs say what something is and how to use it. No asides that justify a choice (those go in the commit message or design.md), and no lists that go stale.
- Commit subjects use [Conventional Commits](CONTRIBUTING.md#commit-messages).
- Tests are table-driven where cases share a shape, and use testify's `require` and `assert`.
