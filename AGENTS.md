# bitissues-cli — AGENTS.md

## Commands (from `cli/`)
- `make deps` — go mod download
- `make gen` — go generate ./... (no generators)
- `make fmt` — golangci-lint fmt, then lint
- `make lint` — golangci-lint run --timeout=5m (strict golden config, keep at zero)
- `make test` — go test -race -shuffle=on -count=1 -covermode=atomic -coverpkg=./... ./...
- `make build` — binary to `bin/bitissues-cli`
- `GOWORK=off go build ./... && GOWORK=off go test ./...` — verify the pinned client-go pseudo-version

## Architecture
- Entrypoint `main.go`: godotenv BEFORE logger, go-core-fx/cli-logger, signal context,
  version flags, `internal.Run`, exit codes via `internal/cli/codes`, logger close.
  Three pre-existing `//nolint` directives in main.go (main.go:19,40,48 - build metadata + two urfave/cli reassigns) are template specific; add none.
- Root command `internal/app.go`: `bitissues-cli`, global `--debug`, `--base-url` (env `BITISSUES_URL`), no root action.
- Commands: each command lives in its own `internal/commands/<name>/` package exposing `Command() *cli.Command`
  (`internal/commands/auth/` with children `login`/`logout`, `internal/commands/mcp/`);
  `internal/commands/commands.go` aggregates them. urfave/cli/v3, no fx. Commands are thin
  adapters: parse flags, call a service, map errors to exit codes.
- Config: `internal/config` is env-only (`BITISSUES_URL`, `BITISSUES_TOKEN`).
  The token is never a flag and is never logged.
- Credentials: `internal/credential` writes ONE 0600 `credentials.json` at
  `$XDG_CONFIG_HOME/bitissues/` (fallback `~/.config/bitissues/`) with an atomic temp+rename.
- Auth/session: `internal/auth` boots the `*clientgo.Session` (static token > credentials file,
  base-URL binding) and owns login/logout persistence. `mcp` defers `Session.Save()` for rotated
  tokens; static mode has no save hook.
- Service: `internal/bitissues` wraps the client session with the read operations
  (projects/tasks/comments), filter validation, paging/clamping and domain sentinels. MCP tools
  do no HTTP.
- MCP: `internal/mcp` serves six READ-ONLY tools over `mcpsdk.StdioTransport`. Tools are grouped
  per domain in `internal/mcp/<group>/` (`projects`, `tasks`, `comments`): one `Handler` struct
  per group registers every tool of the group, with one file per tool. Groups depend only on
  `internal/bitissues`; shared packages are `internal/mcp/{tool,toolerr,render,dto}`. Input schemas are inferred from `jsonschema` struct
  tags (`InputSchema: nil`) and output schemas from typed Out structs; results carry
  structuredContent + a text fallback, and failures are sanitized isError messages. Struct-tag
  inference emits only type/properties/required/description, so enums, sort defaults and
  limit/offset bounds are enforced at runtime in `internal/bitissues`. stdout is SDK-only.
- Boot precedence: `BITISSUES_TOKEN` (static-style, wins) > credentials file > fail fast on stderr.
  `internal/auth.Boot` binds stored credentials to the configured base URL; a crash leaves a
  stale file -> ErrSessionExpired.

## Hard rules
- module `github.com/bit-issues/cli`; binary `bitissues-cli`; Go 1.25.7.
- client-go pinned by pushed SHA pseudo-version; gitignored `cli/go.work` with `use (. ../client-go)`;
  NO committed `replace`, NO tags.
- No new `//nolint`; never edit `.golangci.yml`; no testability seams/interfaces just for tests.
- External test packages + `export_test.go` where internals are needed; `t.Parallel()` on every
  test and subtest; source-order convention on every new file.
- Secrets: password TTY-only via `golang.org/x/term`; no token/password in argv, env (except the
  static token), logs, errors or tool output. No presigned `download_url`/`upload_url` in results.
- `internal/{mcp,commands,bitissues,auth}` production code must not write to stdout (guarded by a test).

## Verification
- `make lint`, `make test`, `GOWORK=off go build ./...`, stdout guard, golden search vectors,
  inferred input-schema guard, and the stdio smoke matrix in the task plan.
