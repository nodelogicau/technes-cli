# Staleness

## Purpose
Reporting skills that rest on a withdrawn claim with `technes stale`: how a claim is looked up, what the report says first, and what is said when a claim can't be checked.

## Requirements

### Requirement: Withdrawn reasons are reported
`technes stale` SHALL report each version that is `standing` or on `trial` and has a claim in `rests_on` that was withdrawn, naming every such claim. `--all` SHALL include the others. It SHALL work this out when it is run, and SHALL write nothing to the workspace.

#### Scenario: One reason of two is withdrawn
- **WHEN** a `standing` version rests on two claims and one has been retracted
- **THEN** the version is reported, the retracted claim is named, the other is shown as still standing, and the version's standing is unchanged

#### Scenario: The superseded version's reason is withdrawn
- **WHEN** a claim that only `v1` rests on is retracted, and `v2` is `standing`
- **THEN** `v2` is not reported

### Requirement: The report opens with the reason
For each stale version the report SHALL give, in this order: the withdrawn claim, when, why and what replaced it; the skill, and how many of its reasons still stand; who approved it and when; and that whether to keep, change or retire it is the person's decision. It SHALL NOT recommend one.

#### Scenario: A report is read
- **WHEN** `technes stale` reports `add-axion-release/v1`
- **THEN** its first line says which claim was withdrawn and why, and the skill is named after it

#### Scenario: The claim was withdrawn before the approval
- **WHEN** the retraction is earlier than the person's act
- **THEN** the report says that the skill was approved after its reason had been withdrawn

### Requirement: Claims are looked up through particulars
A reference in the form of a particulars claim id or synthesis id SHALL be looked up through particulars, in the place given by `--claims`, then by `TECHNES_CLAIMS`. With neither, it SHALL be looked up in the workspace that the `particulars` command finds from the technes workspace. The place given SHALL be one of:
- **a directory:** the reference is looked up by running the `particulars` command, if there is one, with that directory as its workspace;
- **an `https://` URL, or an `http://` URL to a loopback host:** the reference is looked up with `GET <url>/api/v1/objects/{id}`, sending `Authorization: Bearer` with the token in `TECHNES_CLAIMS_TOKEN` when one is set.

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

### Requirement: What can't be checked isn't called withdrawn
A reference that can't be resolved SHALL be reported as unresolved, and a record whose content is gone as unavailable. Neither SHALL make a version stale. A report that found nothing stale SHALL still say how many references it couldn't check.

#### Scenario: The claim is in another workspace
- **WHEN** `particulars` doesn't find a claim
- **THEN** the reference is unresolved, and the version isn't reported as stale
