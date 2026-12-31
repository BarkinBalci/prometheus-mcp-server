# Contributing

Development tasks are in `Taskfile.yml`, and `task` lists them. Install [Task](https://taskfile.dev/installation/) or run it as `go tool -modfile=tools/go.mod task`. Before you push, run `task check`. It runs the same checks as CI.

## Reporting issues

Report bugs and request features in [issues](https://github.com/BarkinBalci/prometheus-mcp-server/issues). Report security issues as [SECURITY.md](SECURITY.md) describes, not in an issue.

## Documentation

| Document | Covers |
|---|---|
| [tools.md](docs/tools.md) | Every tool's arguments and output |
| [configuration.md](docs/configuration.md) | Environment variables and defaults |
| [deployment.md](docs/deployment.md) | Docker, Kubernetes and MCP clients |
| [design.md](docs/design.md) | Design decisions |
| [architecture.md](docs/architecture.md) | How the code is organised and the conventions it follows |
| [releasing.md](docs/releasing.md) | Cutting a release |

When you change behaviour, update the document that describes it. If another document needs the same information, link to it rather than copying it.

## Local development

You need:

- Go, at the version in `go.mod`
- Docker, for the integration tests

`task run` serves streamable HTTP on `127.0.0.1:3000/mcp` against `PROM_MCP_URL`. Any Prometheus works, such as `docker run --rm -p 127.0.0.1:9090:9090 prom/prometheus`.

## Tests

- **Unit tests** (`go test ./...`) cover what needs no Prometheus, such as configuration loading.
- **Integration tests** (`test/`, build tag `integration`) start one Prometheus container per version in `support.Versions` with the configuration in `test/fixtures`, and call every tool through an in-memory MCP client. The versions run in parallel.

```sh
task test-integration
go test -tags integration -run 'TestTools/v3.4.2' ./test/     # one version
go test -tags integration -run 'TestTools/.*/Errors' ./test/  # one case on every version
```

To add a Prometheus version, add it to `support.Versions` and run the suite. A case that behaves differently on the new version needs a fix or an entry in [design.md](docs/design.md), not a skip.

## Commit messages

Start each commit subject with a [Conventional Commits](https://www.conventionalcommits.org/) prefix. GoReleaser groups the release changelog by it:

| Prefix | Changelog group |
|---|---|
| `feat:` | Features |
| `fix:` | Bug fixes |
| `perf:` | Performance |
| `docs:` | Documentation |
| `test:`, `ci:`, `chore:`, `build:` | left out |
| anything else, such as `refactor:` | Other |

A scope and `!` for breaking changes are fine: `feat(query)!: rename the time argument`. Keep the subject short, in the imperative, without a trailing period.

## Version stamping

`task build` stamps `main.version` with the output of `git describe`. Set `VERSION=x` to override it. Release builds stamp the tag without its `v`. `-version` prints it.
