## MODIFIED Requirements

### Requirement: Claims are looked up through particulars
A reference in the form of a particulars claim id or synthesis id SHALL be looked up by running the `particulars` command, if there is one, in the workspace given by `--claims`, then `TECHNES_CLAIMS`, then the one it finds from the technes workspace. No other reference SHALL be passed to a command. The tool SHALL NOT read claim files itself, and SHALL work without `particulars`.

#### Scenario: particulars isn't installed
- **WHEN** `technes stale` is run where there is no `particulars` command
- **THEN** it exits 0, reports no version as stale, and says how many reasons couldn't be checked and why

#### Scenario: particulars doesn't give the reason
- **WHEN** the installed `particulars` says that a claim is retracted and not why
- **THEN** the version is reported as stale, and the report says that the reason isn't available

#### Scenario: The skill rests on a retracted synthesis
- **WHEN** a version's `rests_on` names a synthesis id, and `particulars show` gives that synthesis as retracted with a reason
- **THEN** the version is reported as stale with the synthesis first, its reason given, and `show` says who recorded the synthesis
