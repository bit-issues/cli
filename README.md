# bitissues-cli

`bitissues-cli` is the command-line client and read-only MCP server for BitIssues. It talks to the
BitIssues REST API through [`github.com/bit-issues/client-go`](https://github.com/bit-issues/client-go)
over HTTP; it does not import backend internals and does not touch a database.

## Install

The module is not tagged; the MCP work is on branch `mcp/cli`. Build from source with `make build`
(binary at `bin/bitissues-cli`), put it on `PATH`, and ensure the host can reach the BitIssues REST
API.

## Commands

```
bitissues-cli auth login    # TTY password (echo off), writes one 0600 credentials.json
bitissues-cli auth logout   # revokes the stored token and deletes the file
bitissues-cli mcp           # serves six read-only tools over stdio JSON-RPC
```

There is no `auth status` command. `mcp` never prompts and never writes to stdout except protocol
frames: logs and errors go to stderr.

## Configuration

| Variable | Purpose |
|---|---|
| `BITISSUES_URL` | API base URL, **including** the `/api/v1` prefix (or `--base-url`) |
| `BITISSUES_TOKEN` | static access token; wins over the file and never refreshes |
| `BITISSUES_EMAIL` | optional default email for `auth login` (the password is never an env var) |
| `XDG_CONFIG_HOME` | base dir for `bitissues/credentials.json` (fallback `~/.config`) |
| `DEBUG` | root `--debug` flag source; raises the logger level |
| `LOG_LEVEL`, `LOG_FORMAT`, `LOG_OUTPUT`, `NO_COLOR` | go-core-fx/cli-logger settings; `mcp` forces log output to stderr even when `LOG_OUTPUT=stdout` |

The canonical contract reserves `$XDG_CONFIG_HOME/bitissues/config.json` (fallback
`~/.config/bitissues/config.json`) for `{base_url}`, with `BITISSUES_URL` taking precedence. The
current binary reads only `--base-url`/`BITISSUES_URL`; no config file is read in this wave.

Credentials live at `$XDG_CONFIG_HOME/bitissues/credentials.json`, falling back to
`~/.config/bitissues/credentials.json`. The file is mode `0600`, written atomically (temp 0600
plus rename), and holds the token pair, login profile, canonical `base_url` and `saved_at`.
Credentials are **bound to the API base URL** they were minted against: a mismatch fails with
`stored credentials belong to a different API base URL - run 'bitissues-cli auth login'`
(`ErrBaseURLMismatch`). `BITISSUES_URL` must include `/api/v1`.
`mcp` boots from `BITISSUES_TOKEN` first, then the file; with neither it exits non-zero with
`not logged in - run 'bitissues-cli auth login'` and emits no stdout. On a clean exit the current
tokens are saved again (save-on-exit), so a rotation survives; a crash can leave a stale file,
which surfaces as `session expired - log in again` and requires a fresh login.

## MCP tools (read-only)

`list_projects`, `get_project`, `list_tasks`, `get_task`, `list_task_comments`, `get_comment`.

All tools are annotated `readOnlyHint`/`idempotentHint`/`openWorldHint` (plus `destructiveHint=false`). Every result has a text content block and `structuredContent`; list tools echo `total`/`limit`/`offset` and add `Showing N of M; use offset to page` when more pages exist. To fit the MCP client result budget, a page can be shortened with the note `output truncated to N items to fit the result budget; narrow the query or use offset` (48 KiB marshaled cap); `description`/`content` append ` [truncated]` after 2000 runes. Presigned attachment URLs are never returned. There are no write tools and no catch-all "call a method" tool.

## Claude Code registration

Local stdio is supported in **Claude Code and Cowork on the operator's machine**:

```sh
claude mcp add --transport stdio bitissues -- bitissues-cli mcp
```

Set `BITISSUES_URL` and either `BITISSUES_TOKEN` or a prior `auth login` in that environment.
An equivalent `.mcp.json` entry spawns the same process:

```json
{
  "mcpServers": {
    "bitissues": {
      "command": "bitissues-cli",
      "args": ["mcp"],
      "env": { "BITISSUES_URL": "https://bitissues.example/api/v1" }
    }
  }
}
```

The exact stdio `.mcp.json` schema is documented at `code.claude.com/docs/en/mcp`, not in the
general connector-building docs; consult that page before hand-editing a config file.

**Not supported:** adding this as a hosted connector for `claude.ai` chat - that surface has no
local stdio and no access to the operator's credentials file. A remote HTTP/Streamable-HTTP
transport and an MCPB/plugin packaging path are deferred items; no directory submission happens
in this wave.

Verify with MCP Inspector:

```sh
npx @modelcontextprotocol/inspector --cli bitissues-cli mcp --method tools/list
npx @modelcontextprotocol/inspector --cli bitissues-cli mcp \
  --method tools/call --tool-name list_projects --tool-arg limit=5
```

## Smoke evidence

The reproducible stdio smoke matrix and captured per-item artifacts live at workspace-root
[`docs/plan/20261028-bitissues-mcp/smoke/2026-11-30.md`](../docs/plan/20261028-bitissues-mcp/smoke/2026-11-30.md)
(and `2026-11-30-artifacts/`), not in this repo. The recorded stub-mode run is 21 PASS / 3 SKIP;
the real-backend pass remains a wave-7 gate.

## Trust boundary

Reads are **unscoped**: the refresh token grants READ access to the WHOLE tracker (no per-user
scoping), and the model may echo that data to a cloud LLM. Run the MCP server only in trusted
contexts. The password is TTY-only (x/term, echo off), never a flag or env var; the password and
tokens are never logged, in errors, or written to disk by client-go. The MCP process never prompts
and accepts no credential over the protocol.

**Limitations:** read/search only - no create, change, transition or comment; attachments (and
their presigned URLs) are not returned. Deferred, NOT available in this wave: HTTP transport,
write tools, a read-scoped PAT, a per-credential project allowlist, and MCPB/plugin packaging. The
PAT and project allowlist are separate tracked board items.

## Development

```
make build    # bin/bitissues-cli
make fmt
make lint     # zero issues
make test
```

Local cross-repo development uses a gitignored `cli/go.work` with `use (. ../client-go)`.
`GOWORK=off go build ./...` verifies that the pinned client-go pseudo-version in `go.mod`
resolves from the module proxy. This module is never tagged. `go.mod` pins client-go
`v0.0.0-20261124044531-faf8f021da2b` while backend pins `v0.0.2-0.20261128014833-58a5eae35438`;
reconciling the two revisions is an open final-gate item (the stub smoke found no read-wire
difference). client-go has an owner-created `v0.0.1` tag on its master; agents never tag.

Exit codes: `0` success, `1` bad params/config, `2` external failure, `3` output failure,
`4` internal failure.
