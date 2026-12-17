## 1. A source of claims

- [x] 1.1 In `internal/claims`, put the command lookup (show, the lineage fallback, exit-code mapping) behind a source, with no change to what it returns
- [x] 1.2 Add an HTTP source: `GET <base>/api/v1/objects/{id}` with `Accept: application/json`, `User-Agent: technes/<version>`, the bearer token from `TECHNES_CLAIMS_TOKEN` when set, no redirects, the existing `Timeout`, and at most 1 MiB read
- [x] 1.3 Map its answers as the design's table says: 200 to `read`, 404 to no such claim, 401/403 and no answer as sticky, any other status unresolved with the server's message; never put the token in a reason
- [x] 1.4 Choose the source in `claims.New`: an `https://` or `http://` value is a URL, anything else a directory; refuse `http://` to a host other than loopback with a usage error, exit 2

## 2. Reporting

- [x] 2.1 Give `Where` `url` and `token`, and make `Locate` report a URL without contacting it
- [x] 2.2 Show the URL and whether a token is set in `technes workspace`'s text
- [x] 2.3 Update the `--claims` help to say it takes a directory or a URL, and name `TECHNES_CLAIMS_TOKEN`

## 3. Tests

- [x] 3.1 One test for each scenario of the modified `staleness` and `workspace` requirements, with an `httptest` server that serves `/api/v1/objects/{id}` from fixtures
- [x] 3.2 Test that the same claim gives the same `stale` and `show` JSON from the particulars stand-in and from the HTTP server
- [x] 3.3 Test that a redirect isn't followed, and that the token appears in no output, error or reason

## 4. Docs and checks

- [x] 4.1 README: claims by URL, `TECHNES_CLAIMS_TOKEN`, the loopback rule, and how a hosted technes reaches the person's particulars
- [x] 4.2 Run `go test ./...`, golangci-lint, `GOOS=windows go vet` and `make cross`
