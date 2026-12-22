## MODIFIED Requirements

### Requirement: Saying which workspace is used
`technes workspace` SHALL report the workspace that a verb run in the same place would use: its `root`, `found_by` (`flag`, `env`, `marker` or `pointer`), the `pointer` followed when there was one, its `format` and its `person`.

It SHALL also report `claims`, saying how the claims would be looked up:
- `given_by`: `--claims`, `TECHNES_CLAIMS`, `particulars` or `none`;
- `root`, when the claims are in a directory;
- `url`, `token` (`true` or `false`) and `signed_in` (`true` or `false`), when they are reached over HTTP;
- a `note`, when there are none.

For `particulars`, the root SHALL be the one `particulars workspace` gives when run in the workspace's root. A URL SHALL be reported without contacting it, and the token's value SHALL NOT be reported. Not finding claims SHALL NOT be an error.

#### Scenario: Found by walking up
- **WHEN** `technes workspace --json` is run inside a workspace
- **THEN** standard output holds `root`, `found_by` `marker`, `format` and `person`

#### Scenario: Claims beside a pointer
- **WHEN** `repo/.technes` names `~/practice`, `repo/.dkf` names `repo/knowledge`, and no particulars workspace is found from `~/practice`
- **THEN** `claims.given_by` is `none`, its note says particulars found no workspace, and the command exits 0

#### Scenario: particulars isn't installed
- **WHEN** `technes workspace` is run where the `particulars` command can't be found
- **THEN** `claims.given_by` is `none`, the note says the command isn't installed, and the command exits 0

#### Scenario: Claims over HTTP
- **WHEN** `TECHNES_CLAIMS` is `https://host/particulars`, `TECHNES_CLAIMS_TOKEN` is set, and there is no sign-in
- **THEN** `claims` is `{"given_by":"TECHNES_CLAIMS","url":"https://host/particulars","token":true,"signed_in":false}`, no request is made, and the token appears nowhere in the output
