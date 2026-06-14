# cron-prompt-router

`cron-prompt-router` is a small HTTP router for prompt requests. It matches the longest configured prefix, dispatches to a named handler, and logs every decision so cron-driven prompt jobs are easy to audit.

## Quick start

Start the server with a rules file:

```sh
go run . serve --rules routes.ini
```

A short `routes.ini` for cron prompts:

```ini
# Longest matching prefix wins.
cron/daily = daily-report
cron/retry = retry-audit
cron/alert = alert-triage
chat = chat-handler
```

Send a request:

```sh
curl -sS http://127.0.0.1:8080/route -H 'Content-Type: application/json' -d '{"prompt":"cron/retry failed job 421"}'
```

```json
{"handler":"retry-audit","prefix":"cron/retry"}
```

The server writes one log line per decision:

```text
2026/01/12 09:14:03 route handler=retry-audit prefix="cron/retry" prompt_len=24
```

## How it works

- `ParseRules` reads `prefix = handler` lines and ignores blanks and `#` comments.
- Duplicate prefixes keep the last handler in the file.
- `NewRouter` sorts rules by descending prefix length, so the most specific rule wins.
- `Route` checks `strings.HasPrefix`, logs the chosen handler, and returns the matched prefix.
- `POST /route` decodes a JSON prompt, calls `Route`, and returns the handler name.
- Unmatched prompts are logged with `handler=none` and return HTTP 404.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--rules` | `routes.ini` | Route table with `prefix = handler` entries. |
| `--addr` | `127.0.0.1:8080` | Address for the HTTP listener. |

## HTTP contract

Request body:

```json
{"prompt":"cron/daily summarize failures"}
```

Response status and body:

| Status | Body |
| --- | --- |
| `200` | `{"handler":"daily-report","prefix":"cron/daily"}` |
| `400` | `{"error":"prompt required"}` |
| `404` | `{"error":"no route"}` |
| `405` | `{"error":"method not allowed"}` |

Only `POST` is accepted. The request body limit is 1 MiB.

## Project layout

- `main.go` parses the CLI, opens the rules file, and serves `/route`.
- `router.go` contains rule parsing, prefix matching, and decision logging.
- `router_test.go` holds table-driven tests for parsing and routing.
- `routes.ini` is the sample cron route table.

## Development

```sh
go test ./...
go vet ./...
```

The project uses only the Go standard library and has no external modules.

## Limitations and license

Rules load once at startup; restart after editing `routes.ini`. Prefix matching is byte-oriented and case-sensitive. Logs go to standard error through the standard `log` package.

Released under the MIT License. Source: https://github.com/576eetok/cron-prompt-router
