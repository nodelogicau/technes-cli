## MODIFIED Requirements

### Requirement: Claims are looked up through particulars
A reference in the form of a particulars claim id or synthesis id SHALL be looked up by running the `particulars` command, if there is one, in each workspace given by `--claims`, which MAY be given more than once, or else by `TECHNES_CLAIMS`, which MAY hold a list separated as `PATH` is, or else in the one it finds from the technes workspace. No other reference SHALL be passed to a command. The tool SHALL NOT read claim files or workspace files itself, and SHALL work without `particulars`.

#### Scenario: particulars isn't installed
- **WHEN** `technes stale` is run where there is no `particulars` command
- **THEN** it exits 0, reports no version as stale, and says how many reasons couldn't be checked and why

#### Scenario: particulars doesn't give the reason
- **WHEN** the installed `particulars` says that a claim is retracted and not why
- **THEN** the version is reported as stale, and the report says that the reason isn't available

#### Scenario: The skill rests on a retracted synthesis
- **WHEN** a version's `rests_on` names a synthesis id, and `particulars show` gives that synthesis as retracted with a reason
- **THEN** the version is reported as stale with the synthesis first, its reason given, and `show` says who recorded the synthesis

#### Scenario: Workspaces are given in a variable
- **WHEN** `TECHNES_CLAIMS` holds two workspaces separated by the system's list separator, and no `--claims` is given
- **THEN** both are asked about every reference

#### Scenario: The flag replaces the variable
- **WHEN** `TECHNES_CLAIMS` names workspace A and `--claims B` is given
- **THEN** only B is asked

### Requirement: What can't be checked isn't called withdrawn
A reference that can't be resolved SHALL be reported as unresolved, and a record whose content is gone as unavailable. Neither SHALL make a version stale. A report that found nothing stale SHALL still say how many references it couldn't check. When several workspaces were asked, an unresolved reference SHALL say how many were asked and name any that couldn't answer.

#### Scenario: The claim is in another workspace
- **WHEN** `particulars` doesn't find a claim
- **THEN** the reference is unresolved, and the version isn't reported as stale

#### Scenario: No workspace given has the claim
- **WHEN** three workspaces are given and none has the claim
- **THEN** the reference is unresolved, saying that none of the 3 asked has it

## ADDED Requirements

### Requirement: Every workspace given is asked
When more than one claims workspace is given, every reference SHALL be looked up in all of them, and the lookup SHALL NOT stop at the first workspace that has it. The result SHALL NOT depend on the order in which the workspaces were given. A workspace that can't be used, because it isn't a workspace, `particulars` times out in it, or it fails, SHALL be set aside on its own for the rest of the run, and the others SHALL still be asked. A workspace given twice SHALL be asked once.

#### Scenario: The claim is in the second workspace
- **WHEN** `--claims A --claims B` is given, and only B has a retracted claim that a `standing` version rests on
- **THEN** the version is reported as stale

#### Scenario: One workspace is gone
- **WHEN** `--claims A --claims B` is given, A has no `dkf.yaml`, and B has the claim
- **THEN** the claim is looked up in B, and the report names A as a workspace that couldn't be used

#### Scenario: The order doesn't matter
- **WHEN** the same two workspaces are given in either order
- **THEN** the report is the same

### Requirement: A claim withdrawn in any workspace is withdrawn
When the workspaces that have a claim disagree, and any of them gives it as withdrawn, the reference SHALL be withdrawn. The report SHALL name the workspaces that withdrew it and those where it still stands, and SHALL NOT say which copy is right. Otherwise a claim that stands in any workspace SHALL stand, and one that is only unavailable SHALL be unavailable. JSON SHALL give each workspace that has the reference, or couldn't answer, in `found_in` with its `id`, `root` and `status`, when more than one workspace was asked.

#### Scenario: A copy hasn't seen the retraction
- **WHEN** workspace A has a claim as retracted and workspace B, a clone of A, has it standing, and a `standing` version rests on it
- **THEN** the version is reported as stale, the report says the claim was retracted in A and still stands in B, and `found_in` lists both

#### Scenario: Both copies agree
- **WHEN** A and B both have a claim standing
- **THEN** the claim stands, and `found_in` lists both

#### Scenario: One workspace only
- **WHEN** one workspace is given
- **THEN** no reason has `found_in`, and the report is worded as it was before this change
