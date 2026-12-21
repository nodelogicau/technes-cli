## Why

A person whose claims are in a hosted particulars store can't have their
skills' reasons checked in Claude Desktop. The extension's claims setting
takes only a folder, so every reason is unchecked, and a withdrawn one is
never reported. On 2026-12-19 this was the case for all eight reasons of a
person's six standing skills.

technes can already look claims up at a URL, with a token from
`TECHNES_CLAIMS_TOKEN`. A setting for the token wouldn't be enough. The
hosted gateway (`memory-workers`) issues no lasting token: an OAuth access
token lives an hour, and a trusted service's token at most 15 minutes. A
pasted token would stop working within the hour. The gateway does give
refresh tokens to a client that signs in, so technes has to sign in itself.

Also, the gateway runs `particulars` 0.24.0, which has no
`GET /api/v1/objects/{id}`; that came with 0.26.0. Today technes would
report each claim there as missing.

## What Changes

- **`technes claims login <url>`** signs the person in to a hosted
  particulars in their browser, and keeps the sign-in on this computer. It
  uses what the gateway already offers remote MCP clients: discovery, client
  registration, and an authorization code with PKCE.
- **`technes claims logout <url>`** revokes and removes it, and **`technes
  claims status`** lists the sign-ins and when each was made.
- **Lookups use the sign-in** for the URL they ask, and renew it as needed.
  `TECHNES_CLAIMS_TOKEN`, when set, still comes first. No other verb opens a
  browser: without a working sign-in, the reasons are unchecked and the
  report gives the command to run.
- **An older server still answers.** When a server doesn't have the claim's
  own view, technes asks for its lineage, as it already does with an older
  `particulars` command. That says whether a claim was withdrawn, but not why.
- **The Desktop extension gains a claims URL setting**, beside the claims
  folder. It never asks for a token.

## Capabilities

### New Capabilities

- `claims-sign-in`: signing in to a hosted particulars, where the sign-in is
  kept, how it is renewed and removed, and what is never shown.

### Modified Capabilities

- `staleness`: which credential a lookup over HTTP sends, and the fallback to
  lineage.
- `workspace`: `technes workspace` says whether there is a sign-in for the URL.
- `mcp-bundle`: the claims URL setting.

## Impact

- **Code:**
  - `internal/signin` (new): the sign-in, its file and its renewal;
  - `internal/claims/server.go`: the credential and the fallback;
  - `internal/cli`: the `claims` verb, and the unfilled URL setting in `serve`;
  - `internal/claims/where.go`: the sign-in in `technes workspace`.
- **Dependencies:** `golang.org/x/oauth2` becomes direct. It is already in the
  build through the MCP Go SDK, whose `auth` package runs the flow.
- **Bundle and docs:** `bundle/manifest.json.tmpl`, the checks in
  `scripts/build-bundle.sh`, README, and the `technes` skill.
- **memory-workers:** nothing has to change there. Two changes would help,
  each separate work in that repository:
  - moving its `particulars` to 0.26.0, so that reports give the reason for a
    withdrawal;
  - a read-only scope (see the design's risks).
- **Other changes:** `claims-from-several-workspaces` splits `TECHNES_CLAIMS`
  as `PATH` is split, which would break a URL at its `:`. Whichever lands
  second has to settle that.
