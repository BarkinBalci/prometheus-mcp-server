# Tools

Every tool is read-only. Results have two text blocks: a description, then JSON inside an untrusted-data wrapper (`<untrusted-user-data-…>` tags). An empty list has only the description. Errors come back as `Error running <tool>: <message>`.

## Shared arguments

- **Times** (`time`, `start`, `end`) are RFC 3339, Unix seconds, `now`, or `now-<duration>` such as `now-6h`. `end` defaults to now and `start` to one hour before `end`.
- **`limit`** is the most items to return, capped by `PROM_MCP_MAX_RESULTS`. The description says when there are more.
- **`match`** is a series selector, such as `up` or `{job="api"}`. It defaults to every series.

## Read

### query

| Argument | Type | |
|---|---|---|
| `query` | string | required; a PromQL expression |
| `time` | time | default now |
| `limit` | integer | default 100 series |

Returns `{"resultType", "result", "warnings"}`. `resultType` and `result` are as in Prometheus's [HTTP API](https://prometheus.io/docs/prometheus/latest/querying/api/#expression-query-result-formats). `warnings` holds Prometheus's warnings and infos, if any.

### query-range

| Argument | Type | |
|---|---|---|
| `query` | string | required; a PromQL expression |
| `start`, `end` | time | default the last hour |
| `step` | duration | time between points, such as `30s` or `5m`; default about 60 points, at most 1000 |
| `limit` | integer | default 20 series |

Returns the same shape as `query`, with a `matrix` result. The description names the step.

## Metadata

These look only at series with samples between `start` and `end`, except `list-targets` and `list-alerts`, which show the current state.

### list-metrics

| Argument | Type | |
|---|---|---|
| `pattern` | string | regular expression to find anywhere in the name |
| `match`, `start`, `end` | | see above |
| `limit` | integer | default 100 |

Returns `[{"name", "type", "help"}]`. The series of a histogram or summary (`_bucket`, `_sum`, `_count`) carry its type and help. Recorded metrics have neither.

### list-labels

Takes `match`, `start`, `end` and `limit` (default 100). Returns the label names.

### label-values

| Argument | Type | |
|---|---|---|
| `label` | string | required |
| `match`, `start`, `end` | | see above |
| `limit` | integer | default 100 |

Returns the label's values.

### list-targets

| Argument | Type | |
|---|---|---|
| `job` | string | only this job |
| `health` | string | `up`, `down` or `unknown` |
| `limit` | integer | default 100 |

Returns `[{"scrapePool", "labels", "health", "lastError", "lastScrape"}]` for the active targets.

### list-alerts

| Argument | Type | |
|---|---|---|
| `state` | string | `firing` or `pending` |
| `limit` | integer | default 100 |

Returns `[{"activeAt", "annotations", "labels", "state", "value"}]`.
