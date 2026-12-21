## ADDED Requirements

### Requirement: Signing in to a hosted particulars
`technes claims login <url>` SHALL sign the person in to the particulars server at `<url>` with the OAuth 2.1 authorization code flow, for the resource `<url>/mcp`. It SHALL use PKCE with `S256`, check `state`, and receive the redirect on a loopback address. It SHALL print the authorization URL to standard error and try to open it in a browser, and SHALL give up after five minutes. It SHALL say that the sign-in lets this computer read and write the person's claims, and that technes only reads them.

The URL SHALL be one that `--claims` accepts as a URL, otherwise the verb SHALL exit 2 before any request. When the sign-in isn't completed, the verb SHALL exit 1, and any earlier sign-in for that URL SHALL be kept.

No other verb SHALL open a browser or start a sign-in.

#### Scenario: Signing in
- **WHEN** `technes claims login https://host/particulars` is run and the person approves in the browser
- **THEN** it exits 0, and `technes stale --claims https://host/particulars` then looks claims up with no `TECHNES_CLAIMS_TOKEN`

#### Scenario: The person declines
- **WHEN** the redirect carries `error=access_denied`
- **THEN** it exits 1, saying that access wasn't granted, and no sign-in is stored

#### Scenario: A redirect with another state
- **WHEN** the loopback address receives a code with a `state` that technes didn't send
- **THEN** the code isn't exchanged and no sign-in is stored

#### Scenario: A server without sign-in
- **WHEN** the server publishes no authorization server
- **THEN** it exits 1, and the error names `TECHNES_CLAIMS_TOKEN` as the way to give a token

### Requirement: Where a sign-in is kept
A sign-in SHALL be kept in the person's configuration directory, in a file only they can read on systems with file modes, and never in a technes workspace. It SHALL be used only for the exact base URL signed in to. No output, error or log SHALL contain an access token, a refresh token or an authorization code.

#### Scenario: Another server
- **WHEN** there is a sign-in for `https://host/particulars` and `--claims https://other.example/particulars` is given
- **THEN** the requests to `other.example` carry no `Authorization` header

#### Scenario: File permissions
- **WHEN** a sign-in is stored on macOS or Linux
- **THEN** the file's mode is 0600 and its directory's is 0700

### Requirement: Renewing a sign-in
When the access token has expired or is about to, a lookup SHALL renew it with the refresh token and store what it receives before using it. Processes that share a sign-in SHALL renew it one at a time, and one that waited SHALL use the tokens the other stored. When the server refuses to renew it, the sign-in SHALL be reported as ended.

#### Scenario: The access token has expired
- **WHEN** a report starts two hours after the sign-in
- **THEN** the token is renewed once, the claims are looked up, and the new refresh token is stored

#### Scenario: Two servers renew at once
- **WHEN** two technes processes with the same expired access token look a claim up at the same moment
- **THEN** the server receives one renewal, and both lookups succeed

#### Scenario: The sign-in has ended
- **WHEN** the server refuses the refresh token
- **THEN** every reason is unresolved, the report names `technes claims login <url>`, nothing is called withdrawn, and `technes stale` exits 0

### Requirement: Listing and removing sign-ins
`technes claims status` SHALL list each sign-in's URL and when it was made, without contacting a server. `technes claims logout <url>` SHALL ask the server to revoke the sign-in and SHALL remove it from this computer. It SHALL be removed even when the server can't be reached, and the verb SHALL then say that it wasn't revoked. Without a sign-in for the URL, `logout` SHALL exit 3.

#### Scenario: Signing out
- **WHEN** `technes claims logout https://host/particulars` is run
- **THEN** the server receives a revocation for the refresh token, the file is gone, and the verb exits 0

#### Scenario: Signing out while offline
- **WHEN** the server can't be reached
- **THEN** the file is gone, the verb exits 0, and it says that the sign-in wasn't revoked at the server
