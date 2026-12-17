## Context

`claims.Lookup` (`internal/claims/claims.go`) resolves each reference once per
report:
- It runs `particulars show <id> --json`, or `lineage <id> --depth 1` for a
  particulars without `show`, in the technes workspace's root, adding
  `--workspace` when claims were given.
- `read` turns the JSON into a `Reason`.
- `failed` maps exit codes:
  - 3 is no such claim;
  - 5 is no workspace, which is sticky;
  - a timeout is sticky.

`claims.Locate` reports where claims would come from for `technes workspace`.

particulars' REST views (`docs/rest.md`) give `/api/v1/objects/{id}` the same
value as `show <id> --json`, with `not_found` 404 for an unknown id. Requests
are guarded by a bearer token. memory-workers forwards
`https://<host>/particulars/api/v1/…` to a person's particulars container. It
accepts the person's OAuth token, or a service token whose `aud` is the
store's MCP URL.

## Goals / Non-Goals

**Goals:**

- A hosted technes reports withdrawn reasons from the same person's
  particulars store.
- Every report, verb and MCP answer says the same thing whichever way claims
  are reached.
- A token is never sent in the clear, never written to output, and never taken
  from a flag.

**Non-Goals:**

- Reading claim files, or cloning the particulars repository. technes reads
  no claim file itself.
- Issuing or refreshing tokens. The deployment provides one. memory-workers
  designs that.
- Several claims places. That's `claims-from-several-workspaces`.

## Decisions

### 1. A URL is a claims place, beside a directory

`--claims` and `TECHNES_CLAIMS` take either a directory or a URL. A value
starting with `https://` or `http://` is a URL, and anything else is a
directory, as now. One setting keeps "where are my claims" in one place, and
`technes workspace` can report it as one thing.

*Alternative:* a separate `TECHNES_CLAIMS_URL`. That's two settings that can
conflict, with a precedence rule to learn. Rejected, unless the list form (see
the open question) forces it.

### 2. The base URL is the server's, not the view's

The URL is the particulars server's base, for example
`https://host/particulars`. technes appends `/api/v1/objects/{id}`, with the
id percent-encoded (the id pattern already admits only `[a-z0-9_-]`). A
trailing `/` on the base is dropped.

The same base also suits a local `particulars serve --api --http
127.0.0.1:8484`.

### 3. One source interface, one reader

```
source.show(id) → (json []byte, failure)
  command: exec particulars show (and the lineage fallback)
  http:    GET <base>/api/v1/objects/{id}
```

Both feed the existing `read(ref, out, whole=true)`. HTTP needs no lineage
fallback: every particulars that serves `/api/v1/` has `objects/{id}`.

HTTP failures map onto the current ones:

| HTTP | Reason | Sticky for the report |
|---|---|---|
| 200 | `read` | — |
| 404 | unresolved: "the claims server has no such claim" | no |
| 401, 403 | unresolved: "the claims server refused the token" (or "…needs a token" when none is set) | yes |
| timeout ( `Timeout`, 10s), connection refused, DNS | unresolved: "the claims server gave no answer …" | yes |
| other | unresolved: "the claims server answered <status>: <error.message>" | no |

### 4. Token and transport rules

- The token is read from `TECHNES_CLAIMS_TOKEN`, trimmed. With no token, no
  `Authorization` header is sent, which suits a loopback particulars started
  without one.
- `http://` is allowed only when the host is loopback (`127.0.0.1`, `::1`,
  `localhost`). Any other is a usage error, exit 2, raised when the verb opens
  the reader and before any request.
- Redirects aren't followed. A 3xx is "answered <status>". The token is then
  never sent to an origin other than the one given.
- The client sends `Accept: application/json` and a `User-Agent` of
  `technes/<version>`. It reads at most 1 MiB of a body.

### 5. Reporting

`Where` gains `url` and `token` (`true` or `false`, never the token itself).
For a URL, `given_by` is `--claims` or `TECHNES_CLAIMS` as now, `url` is the
base, and `root` is absent. `technes workspace` doesn't contact the server.
It reports where lookups would go, as it does for a directory it doesn't
open.

## Risks / Trade-offs

- **The token lives in the environment.** That's the siblings' convention for
  `*_HTTP_TOKEN`. memory-workers already passes tokens this way. → The token
  is never echoed, and errors name the variable, not its value.
- **One request per claim.** A report on twenty skills with three reasons each
  is up to sixty GETs, resolved once each per report. Within one data centre
  that's milliseconds each. → Batching would need a particulars view that
  doesn't exist. Revisit if it's measured to matter.
- **A token that expires mid-report.** The 401 makes the rest of that report
  unresolved, not wrong. The next report uses whatever token the environment
  then holds, which is the deployment's to refresh.

## Open Questions

- **List form, with `claims-from-several-workspaces`.** That change splits
  `TECHNES_CLAIMS` with `filepath.SplitList`, and `:` would split a URL.
  Options:
  1. Split on whitespace or newlines instead.
  2. Rejoin a `scheme:` fragment with the piece after it.
  3. Keep URLs in a separate `TECHNES_CLAIMS_URL` list.

  Option 1 is simplest and portable. Decide it in whichever change is applied
  second.
