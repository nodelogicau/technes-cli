# HTTP Serving

## Purpose
Serving technes over HTTP with `technes serve --http`: MCP at `/mcp`, read-only REST views at `/api/v1/` with `--api`, a readiness probe at `/healthz`, a bearer token, and a graceful shutdown, so a hosted container can run one workspace.
## Requirements
### Requirement: Serving MCP over HTTP
`technes serve --mcp --http ADDR` SHALL serve MCP Streamable HTTP at `/mcp` on `ADDR` (`host:port`; `:8080` means every interface) instead of over standard input and output. Each request to `/mcp` SHALL need `Authorization: Bearer <token>`, compared in constant time. The token SHALL be read from the trimmed contents of `--http-token-file`, else from `TECHNES_HTTP_TOKEN`, and never from a flag value. Each session's instructions SHALL be worked out when that session starts.

#### Scenario: A client without the token
- **WHEN** the server has a token and a request to `/mcp` carries none, or a different one
- **THEN** it gets 401 with `WWW-Authenticate: Bearer realm="technes"`

#### Scenario: A session starts after a claim was retracted
- **WHEN** the server has been running, a claim that a standing skill rests on is retracted, and a new client session starts
- **THEN** that session's instructions begin with the withdrawn claim

#### Scenario: A file token
- **WHEN** `--http-token-file` names a file holding a token and a trailing newline
- **THEN** the token without the newline is required

### Requirement: No token only on loopback
With no token, `serve --http` SHALL listen only on a loopback address (`127.0.0.1`, `::1` or `localhost`). It SHALL refuse any other address with exit 2 before it listens, naming `TECHNES_HTTP_TOKEN` and `--http-token-file`.

#### Scenario: Every interface without a token
- **WHEN** `technes serve --mcp --http :8080` is run with no token
- **THEN** it exits 2 and listens on nothing

#### Scenario: Loopback without a token
- **WHEN** `technes serve --mcp --http 127.0.0.1:8080` is run with no token
- **THEN** it serves, and requests to `/mcp` need no token

### Requirement: Readiness and other paths
`GET /healthz` SHALL answer 200 with `{"status":"ok","version":<version>}` without the token. Every path other than `/healthz`, `/mcp` and, with `--api`, `/api/` SHALL be 404.

#### Scenario: A readiness probe
- **WHEN** `GET /healthz` is sent with no token to a server that has one
- **THEN** it gets 200 and the version

### Requirement: Shutting down
On SIGTERM or SIGINT, a server on HTTP SHALL stop accepting connections, let calls in flight finish for up to 30 seconds, and exit 0.

#### Scenario: A container is stopped
- **WHEN** the server gets SIGTERM while a `staleness` call is running
- **THEN** the call's result is sent and the process exits 0

### Requirement: Read-only REST views
`technes serve --api --http ADDR` SHALL serve read-only views under `/api/v1/`, on the same listener as `/mcp` and behind the same token, each with the same value as a verb's `--json` output:
- `skills` is `list`, and `all=true` is `--all`;
- `skills/{name}` and `skills/{name}/v{n}` are `show --history`;
- `stale` is `stale`, and `all=true` is `--all`;
- `validate` is `validate`;
- `status` is `workspace`.

`/api/v1/openapi.json` SHALL describe them. The views SHALL answer GET and HEAD only, and anything else with 405 and `Allow: GET, HEAD`. An unknown, repeated or malformed parameter SHALL be a 400 `usage` error naming it. Errors SHALL be `{"error":{"code","message"}}` with the CLI's codes. Every response SHALL carry an ETag of its body, and `If-None-Match` with it SHALL get 304. Without a token, `/api/` SHALL answer only requests addressed to loopback, and others with 403 `forbidden`. `--api` SHALL work with or without `--mcp`.

#### Scenario: Listing skills
- **WHEN** an app sends `GET /api/v1/skills` with the token
- **THEN** the body equals the JSON `technes list --json` writes for the same workspace

#### Scenario: An unknown skill
- **WHEN** `GET /api/v1/skills/no-such-skill` is sent
- **THEN** it gets 404 with code `not_found`

#### Scenario: A misspelt parameter
- **WHEN** `GET /api/v1/stale?al=true` is sent
- **THEN** it gets 400 with code `usage`, naming `al`

#### Scenario: A write
- **WHEN** `POST /api/v1/skills` is sent
- **THEN** it gets 405 and nothing in the workspace changes

#### Scenario: A workspace with errors
- **WHEN** `GET /api/v1/validate` is sent and the workspace has an error
- **THEN** it gets 200 with the findings `technes validate --json` gives

### Requirement: Asking over HTTP needs a token
`technes serve --mcp --http ADDR --ask-over-http` SHALL refuse to start without a token, on a loopback address too, with exit 2 before it listens, naming `TECHNES_HTTP_TOKEN` and `--http-token-file`. The help of `serve` SHALL say that whoever holds the token can decide as the workspace's person.

#### Scenario: Loopback without a token
- **WHEN** `technes serve --mcp --http 127.0.0.1:8080 --ask-over-http` is run with no token
- **THEN** it exits 2, names both ways to give a token, and listens on nothing

#### Scenario: A client without the token
- **WHEN** the server was started with `--ask-over-http` and a request to call `decide_ask_answer` carries no token, or a different one
- **THEN** it gets 401 and nothing is written

