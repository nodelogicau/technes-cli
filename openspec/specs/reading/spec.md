# Reading

## Purpose
Reading a workspace with `technes list` and `technes show`: the skills and their standing, what a version rests on, who decided about it, and its history.
## Requirements
### Requirement: Skills are listed with their standing
`technes list` SHALL give each skill's newest `standing` version and any newer version, with the standing of each and whether it is stale. `--all` SHALL give every version. A version with no valid act SHALL be shown as having no standing. With `--json` the result SHALL carry `person`, the workspace's person, also when there is no skill.

#### Scenario: A new version is on trial
- **WHEN** `search-web/v1` is `standing` and `v2` is on `trial`
- **THEN** both are listed, and `v1` is the one given as standing practice

#### Scenario: The files changed after the decision
- **WHEN** a file of a `standing` version was changed
- **THEN** it is listed with no standing, and as changed since the person decided

#### Scenario: An empty workspace
- **WHEN** `technes list --json` is run in a workspace made with `--person https://example.com/ada` that has no skill
- **THEN** the result's `person` is `https://example.com/ada`

### Requirement: Who found a reason is apart from who approved the skill
`technes show <skill|version>` SHALL give the version's reasons and the decision about it under separate headings. Each claim SHALL be shown with who recorded it, when that is known. The decision SHALL be shown with whose act it was, when, and under which policy if any. When there is no decision it SHALL say that the person hasn't decided. JSON SHALL hold them as `reasons` and `decision`.

#### Scenario: A harness recorded the claim and the person approved the skill
- **WHEN** a claim was recorded by Ada with Claude, and Ada alone made the skill `standing`
- **THEN** the reason is shown as recorded by Ada with Claude, and the decision as Ada's own

#### Scenario: Nobody has decided
- **WHEN** a version is on `trial` by a harness's act
- **THEN** `show` says that the harness put it on trial and that the person hasn't decided

### Requirement: The history is whole
`show --history` SHALL give every act that names the version's path, in order of `timestamp` and then `id`, with its source, and SHALL mark those that are invalid and those about other files. It SHALL follow `supersedes`, and stop at a reference whose digest doesn't match, saying so.

#### Scenario: An act had no effect
- **WHEN** a harness's `trial` act follows the person's `standing` act
- **THEN** it is listed as invalid, with the decision it would have changed, and the standing is still `standing`

### Requirement: A first act is not told as a return
Where the text output or the decision message tells of a person's decision that gave the standing `drafted`, it SHALL say that they drafted the version when that act is the first about its files, and that they set it back to drafted otherwise. The decision message SHALL tell of such a first act once.

#### Scenario: The person wrote the version
- **WHEN** the only act about `renew-cert/v1` is the person's own, with the standing `drafted`
- **THEN** `technes show renew-cert/v1` says that they drafted it, and not that they set it back

#### Scenario: Deciding later about a draft of their own
- **WHEN** the person answered `drafted` for a skill they wrote, and then runs `technes decide renew-cert/v1`
- **THEN** the message has one line for that act, which says that they drafted it, and none that says it was set back

#### Scenario: The person set a trial back
- **WHEN** a harness drafted a version and put it on trial, and the person then answered `drafted`
- **THEN** `technes show` says that the person set it back to drafted

