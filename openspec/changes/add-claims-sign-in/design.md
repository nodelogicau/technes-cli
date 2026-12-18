## Context

`claims.New(root, given, token)` makes a lookup. For a URL it asks
`GET <base>/api/v1/objects/{id}`, with `TECHNES_CLAIMS_TOKEN` as the bearer
token. It doesn't follow redirects, and a 401 ends the report's lookups.

Checked on 2026-12-19, in memory-workers' code and against a deployment's
public metadata:

- **One resource per store.** `<base>/mcp` is the OAuth resource, and a token
  for it also works at `<base>/api/v1/…`. An unauthenticated request gets a
  401 that names the resource's metadata.
- **The flow.** Authorization code with PKCE `S256`, dynamic client
  registration, public clients (`none`), and a revocation endpoint. Loopback
  redirects are allowed, and the consent page warns about them.
- **Lifetimes.** An access token lives 1 hour. The refresh token lives 30 days
  from the sign-in, and using it doesn't extend that.
- **Rotation.** Each refresh gives a new refresh token. Only the one before it
  is still accepted.
- **No scopes.** The consent page says the client will read and write.
- **Version.** It runs `particulars` 0.24.0, whose only view of one claim is
  `/api/v1/objects/{id}/lineage`.

The MCP Go SDK (v1.9.1, already a dependency) has
`auth.AuthorizationCodeHandler`, which does the discovery, registration, PKCE
and exchange, and has hooks for saving the tokens.

Claude Desktop starts the extension twice, once for each of its clients, so
two processes share one sign-in. It also leaves a blank optional setting as its
placeholder, which `serve` already handles for `--claims`.

## Goals / Non-Goals

**Goals:**

- A person signs in once a month at most, and Desktop then reports withdrawn
  reasons from their hosted claims.
- No token is typed, pasted, printed or put in Desktop's settings.

**Non-Goals:**

- Signing in from Desktop, or from any verb but `claims login`.
- Writing claims, or calling the store's MCP endpoint beyond the one request
  that starts the flow.
- The system keychain (decision 3).
- Signing in on a machine with no browser. `TECHNES_CLAIMS_TOKEN` remains.
- Claims in several places, which is `claims-from-several-workspaces`.

## Decisions

### 1. technes signs in as its own OAuth client

`technes claims login <url>` requests `<base>/mcp` without a token and hands
the 401 to the SDK's handler. It listens on `127.0.0.1` at a free port for the
redirect, prints the authorization URL, opens the browser, and waits up to five
minutes. The client registers as "technes", public, asking for
`authorization_code` and `refresh_token`.

*Instead:* a token setting in Desktop. Rejected: no token the gateway issues
lasts longer than an hour. *Or* long-lived personal tokens in the gateway.
Rejected for now: that is a new kind of credential to issue, list and revoke,
where the flow already there is enough. *Or* a git clone of the hosted
repository as the claims folder. That works today for a person with read access
to it, but is only as fresh as the last pull.

### 2. Only `claims login` is interactive

A server or a report never opens a browser. With no sign-in, or one that has
expired or been revoked, lookups end for that report with "sign in with
technes claims login <url>". The model in Desktop gets that in `staleness`, and
can tell the person.

### 3. One file per server, readable only by the person

Sign-ins are in `<user config dir>/technes/claims/`, one file for each base
URL, named by its hash. The directory is mode 0700 and the file 0600. It holds
the base URL, the client id, the token endpoint, the tokens, and when the
person signed in. It's written to a temporary file and renamed. On Windows the
profile directory's own permissions apply.

They aren't kept in the technes workspace, which is often a git repository.

*Instead:* the system keychain. Rejected for now: it needs a library and
behaves differently on each platform, and the binary is unsigned, so macOS
would ask again after each upgrade.

### 4. Renewal holds a lock

A process that finds the access token within a minute of expiry takes a lock
beside the file, reads the file again, and renews only if nobody else has. It
writes the new tokens before it uses them. Without the lock, two processes
renewing in turn from an old copy could present a refresh token that is no
longer accepted, and lose the sign-in. The lock is waited for no longer than
one lookup's timeout. A 401 for a token that looked valid causes one renewal
and one retry.

### 5. The token goes only where it was issued for

A sign-in is used only when the claims URL, as `Parse` gives it, equals the
one signed in to. The authorization server's endpoints must be `https`, or
loopback. Redirects aren't followed. No output or error contains a token, an
authorization code or a refresh token.

`TECHNES_CLAIMS_TOKEN` comes before a sign-in, so hosted deployments behave as
now.

### 6. A 404 is followed by a request for the lineage

When `/objects/{id}` is 404, technes asks for `/objects/{id}/lineage?depth=1`.
If that answers, the result is used as the command's `lineage` result is:
withdrawn or not, without the reason. If it's a 404 too, the claim isn't there.
This costs one more request for a claim that is really missing. Telling an old
server from a missing claim by its error text would tie technes to that text.

The message for a withdrawal without its reason says that the server's
particulars is too old to give it, not the installed one.

### 7. A second setting in the bundle

`user_config.claims_url` is an optional string, passed as the environment
variable `TECHNES_CLAIMS`. The folder is still `--claims`, so when both are
given the folder is used, as on the command line. `serve` treats a
`TECHNES_CLAIMS` of exactly `${user_config.claims_url}` as not set.

*Instead:* one text setting for a folder or a URL. Rejected: the person would
lose the folder picker, and settings already saved would change type.

## Risks / Trade-offs

- **The sign-in can write.** The gateway has no read-only scope, so a stolen
  file would let someone change the person's claims until it expires or is
  revoked. → technes only ever reads; the file is the person's alone; `login`
  says what is being granted; `logout` revokes it. A read-only scope in
  memory-workers would remove the risk, and `login` should ask for it once it
  exists.
- **It ends after 30 days.** → `claims status` gives the date of the sign-in,
  and reports say what to run. Reasons are then unchecked, never wrongly
  reported as standing.
- **A slow first lookup.** The gateway's container may be asleep, and a start
  can take longer than the 10-second timeout. → The reasons are unchecked for
  that report. Task 5.3 measures it. If it happens in practice, the first
  request gets a longer timeout.
- **`127.0.0.1` can be reached by other local programs.** → PKCE and the
  `state` value make an intercepted or injected code useless.
- **The flow is the SDK's.** An SDK change could alter it. → The tests run it
  against a stand-in gateway that checks PKCE, `resource`, `state` and rotation.
- **Windows needs the CLI too**, for `claims login`. → The README says how to
  get it.

## Open Questions

- Whether the gateway accepts a loopback redirect on a port that differs from
  the registered one. technes registers at each `login` with the port it is
  using, so nothing depends on it.
