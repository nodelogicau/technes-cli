## 1. Serving MCP over HTTP

- [ ] 1.1 Adapt episodes-cli's `httpToken`, `checkHTTPAddr`, `bearer`, mux and `serveHTTPWith` (`internal/cli/cmd_serve.go` @93ae191) into `internal/cli`, with an origin comment, `TECHNES_HTTP_TOKEN` and the realm `technes`
- [ ] 1.2 Add `--http`, `--http-token-file` and `--api` to `serve`, and refuse with exit 2, before finding the workspace: neither `--mcp` nor `--api`; `--api` or `--http-token-file` without `--http`; a tokenless address off loopback
- [ ] 1.3 Make a new `mcp.Server` for each HTTP session in the handler's server function, so each session's instructions are worked out when it starts; leave stdio unchanged
- [ ] 1.4 Serve `GET /healthz` without the token, 404 every other path, and shut down on SIGTERM or SIGINT within 30 seconds, exiting 0
- [ ] 1.5 Say on standard error what is served, where, and whether a token is required, as the siblings do

## 2. Read-only REST views

- [ ] 2.1 Adapt episodes-cli's `internal/api` @93ae191 (strict parameters, errors, ETags, GET/HEAD only, the loopback `Guard`) into `internal/api`, with an origin comment, calling `practice.Reader` instead of tools
- [ ] 2.2 Add the routes `skills`, `skills/{name}`, `skills/{name}/v{n}`, `stale` (`all`), `validate` and `status`, each encoding what its verb's `--json` does
- [ ] 2.3 Write `openapi.json` for the routes, and serve it at `/api/v1/openapi.json`

## 3. Tests

- [ ] 3.1 One test for each scenario of `http-serving` and of the modified `mcp-server` requirement, using `httptest` and the existing workspace fixtures
- [ ] 3.2 Test that each REST view's body equals its verb's `--json` output for the same workspace
- [ ] 3.3 Test that two HTTP sessions, one started after a claim is withdrawn in the particulars stand-in, get different instructions

## 4. Docs and checks

- [ ] 4.1 README: serving over HTTP, the token and loopback rules, `/healthz`, and the REST views table
- [ ] 4.2 Update `serve`'s help text to cover `--http`, `--api` and the token
- [ ] 4.3 Run `go test ./...`, golangci-lint, `GOOS=windows go vet` and `make cross`
