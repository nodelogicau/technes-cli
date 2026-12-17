## Why

technes looks up the claims a skill rests on by running the `particulars`
command against a particulars workspace on the same disk. A hosted technes has
neither. memory-workers runs each store in its own container, with its own
copy of one git repository. A person's claims live in their particulars
container, reachable only through the gateway.

Without a way to reach them, every reason in the cloud is unresolved. The
warning that a skill rests on a withdrawn claim, which is what technes is
for, would never be given.

particulars already serves what technes asks it for over HTTP.
`GET /api/v1/objects/{id}` has the same value as `particulars show <id> --json`.
The gateway serves it per person at `https://<host>/particulars/api/v1/…`.

## What Changes

- **`--claims` and `TECHNES_CLAIMS` may be an `https://` URL**: the base of a
  particulars server with its REST views on. Claims are then looked up with
  `GET <base>/api/v1/objects/{id}`, and no command is run. A directory works
  as now.
- **The token comes from `TECHNES_CLAIMS_TOKEN`** and is sent as
  `Authorization: Bearer`. It's never taken from a flag value. In
  memory-workers, the gateway gives a technes container a token that can read
  only that person's particulars views.
- **Plain `http://` is allowed only to loopback**, so a token is never sent in
  the clear. Any other `http://` URL is a usage error, exit 2.
- **Answers map onto what technes already says:**
  - 200 is read exactly as `show`'s output.
  - 404 is "no such claim" (unresolved).
  - 401 or 403 means the server refused the token. It's unresolved for every
    claim in the report, as an unreachable workspace is now.
  - A timeout, or a failure to connect, is also unresolved for every claim.
  - Any other status leaves that claim unresolved.
- **`technes workspace` reports a URL** in `claims.url` instead of
  `claims.root`, and whether a token is set. It makes no request.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `staleness`: claims are looked up through particulars, by command or over
  HTTP.
- `workspace`: `claims` can be a URL.

## Impact

- **Code:**
  - `internal/claims`: `Lookup` gets a source that is either the command or
    an HTTP client. Both feed the existing `read`, so `Reason` and every
    wording built on it are unchanged.
  - `Locate` reports a URL.
  - `internal/cli/root.go`: the `--claims` help, and the URL check.
- **Docs:**
  - README: where claims are looked up, and the hosted case.
  - The `technes` skill doesn't change. It names `technes workspace`, not how
    claims are reached.
- **Interaction with `claims-from-several-workspaces`** (proposed, not yet
  applied): that change splits `TECHNES_CLAIMS` with `filepath.SplitList`,
  which splits `https://host` at its colon. Whichever is applied second has to
  settle the list form. See the design's open question.
- **Elsewhere:** memory-workers issues the read-only token and sets
  `TECHNES_CLAIMS` and `TECHNES_CLAIMS_TOKEN` for a technes container. That's
  in its own repo.
