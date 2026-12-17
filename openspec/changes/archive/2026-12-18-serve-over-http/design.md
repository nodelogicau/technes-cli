## Context

`technes serve --mcp` (`internal/cli/serve.go`) builds one `mcp.Server` and
runs it on stdio. `mcp.New` works out the instructions once, when it's called.
Everything else, including the tools, the skills list and resource reads, is
read from the workspace at each request.

memory-workers' memsync starts a store with
`<cli> serve --mcp --api --workspace <dir> --http <addr>`, hardcoded in
`memsync/run.go`. It passes the bearer token in the variable named by
`CLI_TOKEN_ENV`, and waits for `GET /healthz` to answer 200. The gateway
puts that token on every request it forwards. The siblings implement this
identically. episodes-cli's `cmd_serve.go` and `internal/api` @93ae191 are the
most compact copy.

## Goals / Non-Goals

**Goals:**

- technes can be started by memsync exactly as the other stores are.
- HTTP behaves as in the siblings, so the token rules, the loopback rule,
  `/healthz`, shutdown and REST conventions are learnt once.
- Stale skills still open every session, however long the server has run.

**Non-Goals:**

- Writing over HTTP. technes serves; `decide` stays a verb the person runs.
- TLS. That's left to a proxy, as in the siblings.
- Fetching the workspace's git remote. Keeping a hosted copy current is
  memsync's job.
- Claims over HTTP. That's the separate `claims-over-http` change. This one
  serves over HTTP whatever claims lookup the process has.

## Decisions

### 1. Port the sibling's HTTP layer, not share it

Copy `httpToken`, `checkHTTPAddr`, `bearer`, the mux and `serveHTTPWith` from
episodes-cli, with an origin comment, renaming `EPISODES_` to `TECHNES_` and
the realm to `technes`. The README already says a shared module across the
four CLIs is due, and this adds one more copy with the same convention.

*Alternative:* import episodes-cli as a module. That would tie technes's
release to a sibling's internals. No.

### 2. A server per HTTP session

`sdk.NewStreamableHTTPHandler` takes a function that picks the server for a
request. technes calls `mcp.New` there for each new session (a request with no
`Mcp-Session-Id`), and reuses that session's server afterwards. The SDK
handler already keys sessions this way when it's given a fresh server.

As a result, the instructions are worked out at each session's start, as the
spec already says for stdio. Building a server costs one read of the workspace
and one lookup per distinct claim, the same as starting `technes serve` today.

*Alternative:* one server, with instructions recomputed on `initialize`
through middleware. The SDK has no hook to change instructions after
`NewServer`. A server per session is the supported shape.

### 3. REST views run the verbs in-process

episodes' `api.Handler` calls MCP tools through a `Caller`. technes's two
tools cover only `stale` and `show`. So the REST handler runs the verb itself:
`Execute` with `--json`, `--workspace` the served root, and positionals after
`--`. It gets a fresh `app`, an empty stdin, no terminal, and `TECHNES_CLAIMS`
set to the claims the server was given (since `validate` takes no
`--claims`).

Each view's body then equals the verb's `--json` output by construction. It
is compacted, so the key order is kept. Exit 0, and `validate`'s exit 4 with a
report, are 200. Any other exit is the error the verb wrote to standard error,
mapped by its code.

*Alternative:* calling `practice.Reader` and the verbs' encoders directly. That
gives a second path to each value, which could drift.

The routes:

| Route | Query | Same value as |
|---|---|---|
| `/api/v1/skills` | `all` | `list [--all] --json` |
| `/api/v1/skills/{name}` | — | `show <name> --history --json` |
| `/api/v1/skills/{name}/v{n}` | — | `show <name>/v<n> --history --json` |
| `/api/v1/stale` | `all` | `stale [--all] --json` |
| `/api/v1/validate` | — | `validate --json` (exit 4 is still 200, with the findings) |
| `/api/v1/status` | — | `workspace --json` |
| `/api/v1/openapi.json` | — | the OpenAPI 3.1 document |

The conventions are copied from particulars' `docs/rest.md`:
- GET and HEAD only, otherwise 405 with `Allow`;
- strict parameters;
- `{"error":{"code","message"}}` with the CLI's codes mapped to statuses
  (`not_found` 404 for an unknown skill or version);
- an ETag over the body, with `Cache-Control: no-cache`;
- without a token, `/api/` answers only requests addressed to loopback.

### 4. What `serve` needs

`serve` refuses with exit 2, before looking for a workspace, in four cases:
- neither `--mcp` nor `--api` is given;
- `--api` is given without `--http`;
- `--http-token-file` is given without `--http`;
- a tokenless `--http` address isn't loopback.

`--trial` affects MCP only. `--json` is still refused, as now.

### 5. Stdio is unchanged

Without `--http`, `serve --mcp` behaves exactly as in 0.2.0: one session and
one server.

## Risks / Trade-offs

- **A per-session server costs each session a claims lookup.** Over HTTP, a
  slow particulars slows `initialize` by up to the lookup timeout. This is the
  same cost stdio has today. A client that reconnects often pays it each
  time. → Accepted; `claims-over-http` makes the lookup one HTTP request per
  claim.
- **A fourth copy of the HTTP layer.** → Origin comments make the copies
  traceable, and a shared module is already planned.
- **The REST views widen what a token reaches.** → The same token already
  reaches the same data over MCP. The views are read-only, and each equals
  what a verb prints.

## Open Questions

- None blocking. memsync's freshness, meaning when a running server sees a
  push to the workspace, is a memory-workers question.
