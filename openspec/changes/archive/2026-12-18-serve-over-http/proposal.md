## Why

The hosted memory deployment, memory-workers, runs each store's CLI unmodified
in a container. It starts every one the same way:
`<cli> serve --mcp --api --workspace /workspace --http :8080`, with a bearer
token in an environment variable and readiness checked at `GET /healthz`.
`technes serve` only speaks MCP over standard input and output, so technes
can't be hosted beside particulars, intentions and episodes. Hosting it is how
claude.ai and Claude Desktop reach a person's skills as a connector.

## What Changes

- **`technes serve --http ADDR`** serves MCP Streamable HTTP at `/mcp` instead
  of over stdio, as the sibling CLIs do.
  - The bearer token comes from `--http-token-file` (trimmed) or
    `TECHNES_HTTP_TOKEN`, never from a flag value.
  - With no token, it listens only on loopback and refuses any other address.
  - `GET /healthz` answers `{"status":"ok","version":…}` without the token.
    Every other path is 404.
  - On SIGTERM or SIGINT it stops accepting connections, lets calls in
    flight finish for up to 30 seconds, and exits 0.
- **Each HTTP session gets instructions worked out when it starts**, not when
  the process started. A long-running server then still opens each session
  with the skills that are stale now.
- **`technes serve --api`** (needs `--http`) serves read-only REST views under
  `/api/v1/` on the same listener, behind the same token:
  - `skills` is `list` (with `all`);
  - `skills/{name}` and `skills/{name}/v{n}` are `show --history`;
  - `stale` (with `all`) is `stale`;
  - `validate` is `validate`;
  - `status` is `workspace`.

  `openapi.json` describes them. The conventions are the siblings':
  GET and HEAD only, strict parameters, the same error codes and statuses,
  and ETags.
- **`serve` needs `--mcp` or `--api`.** Plain `serve` is still refused with
  exit 2, now naming both.

## Capabilities

### New Capabilities

- `http-serving`: serving over HTTP, the token and loopback rules,
  `/healthz`, shutdown, and the read-only REST views.

### Modified Capabilities

- `mcp-server`: "Serving needs --mcp" becomes "Serving needs --mcp or --api".
  Instructions are worked out per session, which matters only over HTTP.

## Impact

- **Code:**
  - `internal/cli/serve.go`: the `--http`, `--http-token-file` and `--api`
    flags, the token and address checks, the mux, and shutdown. Adapted from
    episodes-cli `internal/cli/cmd_serve.go` @93ae191, with an origin
    comment.
  - New `internal/api`, adapted from episodes-cli `internal/api` @93ae191.
    It runs technes's reading verbs in-process, not the MCP tools.
  - `internal/mcp`: a server per session for HTTP.
- **Dependencies:** none new. The go-sdk already has
  `NewStreamableHTTPHandler`.
- **Docs:** the README's MCP section gains HTTP and REST. The `technes` skill
  doesn't change, because it never names `serve`'s flags.
- **Elsewhere:** memory-workers can add a technes store once this is
  released. That work is in its own repo.
