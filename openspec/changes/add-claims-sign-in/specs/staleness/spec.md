## MODIFIED Requirements

### Requirement: Claims are looked up through particulars
A reference in the form of a particulars claim id or synthesis id SHALL be looked up through particulars, in the place given by `--claims`, then by `TECHNES_CLAIMS`. With neither, it SHALL be looked up in the workspace that the `particulars` command finds from the technes workspace. The place given SHALL be one of:
- **a directory:** the reference is looked up by running the `particulars` command, if there is one, with that directory as its workspace;
- **an `https://` URL, or an `http://` URL to a loopback host:** the reference is looked up with `GET <url>/api/v1/objects/{id}`, sending `Authorization: Bearer` with the token in `TECHNES_CLAIMS_TOKEN` when one is set, and otherwise with that of the person's sign-in for exactly that URL, if there is one. When that answers 404, the reference SHALL be looked up with `GET <url>/api/v1/objects/{id}/lineage?depth=1`, and SHALL be unresolved when that is 404 too.

No other reference SHALL be passed to a command or put in a URL. Redirects SHALL NOT be followed. An `http://` URL to any other host SHALL be a usage error, exit 2, before any request. The tool SHALL NOT read claim files itself, and SHALL work without `particulars`.

#### Scenario: particulars isn't installed
- **WHEN** `technes stale` is run where there is no `particulars` command, and no URL is given
- **THEN** it exits 0, reports no version as stale, and says how many reasons couldn't be checked and why

#### Scenario: particulars doesn't give the reason
- **WHEN** the installed `particulars` says that a claim is retracted and not why
- **THEN** the version is reported as stale, and the report says that the reason isn't available

#### Scenario: The skill rests on a retracted synthesis
- **WHEN** a version's `rests_on` names a synthesis id, and `particulars show` gives that synthesis as retracted with a reason
- **THEN** the version is reported as stale with the synthesis first, its reason given, and `show` says who recorded the synthesis

#### Scenario: Claims from a hosted particulars
- **WHEN** `TECHNES_CLAIMS` is `https://host/particulars`, `TECHNES_CLAIMS_TOKEN` is set, and `GET https://host/particulars/api/v1/objects/<id>` gives the claim as retracted with a reason
- **THEN** `technes stale` reports the version as stale exactly as it would for the same answer from `particulars show`, and no command is run

#### Scenario: The token is refused
- **WHEN** the claims server answers 401 for the first reference of a report
- **THEN** every reference in that report is unresolved, the report says that the claims server refused the token, it doesn't contain the token, and it exits 0

#### Scenario: A claim the server doesn't have
- **WHEN** the claims server answers 404 for one reference
- **THEN** that reference is unresolved, and the other references are still looked up

#### Scenario: A token over plain HTTP
- **WHEN** `--claims http://claims.example/particulars` is given
- **THEN** the verb exits 2, the error says that `http://` is only for loopback, and no request is made

#### Scenario: Claims through a sign-in
- **WHEN** the person has signed in to `https://host/particulars`, `TECHNES_CLAIMS` is that URL, and `TECHNES_CLAIMS_TOKEN` isn't set
- **THEN** the claims are looked up with the sign-in's access token

#### Scenario: A token and a sign-in
- **WHEN** `TECHNES_CLAIMS_TOKEN` is set and there is also a sign-in for the URL
- **THEN** the token in `TECHNES_CLAIMS_TOKEN` is sent, and the sign-in is neither used nor renewed

#### Scenario: Neither a token nor a sign-in
- **WHEN** the claims server answers 401 to a request without a token
- **THEN** every reference in that report is unresolved, and the report names `technes claims login <url>` and `TECHNES_CLAIMS_TOKEN`

#### Scenario: A server older than the claim's own view
- **WHEN** `/api/v1/objects/{id}` is 404 and `/api/v1/objects/{id}/lineage` gives the claim as retracted
- **THEN** the version is reported as stale, and the report says that the server's particulars doesn't give the reason
