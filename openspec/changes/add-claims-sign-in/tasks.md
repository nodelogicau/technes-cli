## 1. Sign-in

- [ ] 1.1 `internal/signin`: the store, one file per base URL in the user's configuration directory, modes 0700 and 0600, written by rename
- [ ] 1.2 The lock beside the file, on macOS, Linux and Windows, waited for no longer than one lookup's timeout
- [ ] 1.3 The flow: an unauthenticated request to `<base>/mcp`, the SDK's `AuthorizationCodeHandler`, a loopback listener, the browser, five minutes
- [ ] 1.4 Renewal under the lock: read again, renew, store, then use; one renewal and retry after a 401
- [ ] 1.5 A stand-in gateway for the tests that checks PKCE, `state`, `resource` and refresh token rotation, and counts renewals

## 2. Lookups

- [ ] 2.1 `internal/claims`: `TECHNES_CLAIMS_TOKEN`, else the sign-in for exactly that URL; messages that name `technes claims login`
- [ ] 2.2 The lineage fallback after a 404, with a message for a withdrawal whose reason the server is too old to give
- [ ] 2.3 `technes workspace`: `signed_in`

## 3. Verbs

- [ ] 3.1 `technes claims login`, `logout` and `status`, with `--json`
- [ ] 3.2 `serve`: treat a `TECHNES_CLAIMS` of exactly `${user_config.claims_url}` as not set

## 4. Bundle and docs

- [ ] 4.1 The manifest's `claims_url` setting and `env`; the checks in `scripts/build-bundle.sh`; the test that ties the placeholders to the manifest
- [ ] 4.2 README: hosted claims, signing in and out, the 30 days, and the Desktop settings
- [ ] 4.3 `skills/technes/SKILL.md`: when reasons are unchecked for want of a sign-in, ask the person to run `technes claims login`, and never run it; reinstall the copy

## 5. Checks

- [ ] 5.1 Tests for every scenario, including two processes renewing at once, and a search of all output for tokens
- [ ] 5.2 `go test ./...`, golangci-lint, `GOOS=windows go vet`, `make cross`, `make bundle`
- [ ] 5.3 With the person: sign in to the hosted gateway, run `technes stale`, and time a first lookup when the store is asleep
- [ ] 5.4 With the person: in Claude Desktop, set the claims URL and check that the reasons are looked up, and again after more than an hour
