# Workspace

## Purpose
Making a technes workspace for one person with `technes init`, saying which workspace is used with `technes workspace`, and the `.technes` pointer that finds one from elsewhere.

## Requirements

### Requirement: A workspace is made for one person
`technes init [dir] --person <reference> [--pointer]` SHALL write a workspace `technes.yaml` with `format`, a new `workspace.id` and `person`, an empty index, the directories `skills/` and `acts/`, and a `.gitattributes` that turns off line ending conversion for `skills/`. It SHALL refuse without `--person`, and in a directory that already has a `technes.yaml`. It SHALL NOT replace an existing `.gitattributes`, and SHALL name the line to add. With `--pointer` it SHALL also write `./.technes` naming the new workspace, under the rules of `workspace pointer`. `--pointer` without a `dir` other than the current directory SHALL be a usage error.

#### Scenario: A workspace is made
- **WHEN** `technes init practice --person https://example.com/ada` is run
- **THEN** `technes validate practice` reports no breach and no warning

#### Scenario: No person is named
- **WHEN** `technes init` is run without `--person`
- **THEN** it exits 2, because the person can't be changed once there is an act

#### Scenario: A workspace is made with a pointer
- **WHEN** `technes init practice --person https://example.com/ada --pointer` is run at a repository's root
- **THEN** `./.technes` contains `practice`, and `technes workspace` run there reports the workspace with `found_by` `pointer`

#### Scenario: A pointer without a directory
- **WHEN** `technes init --person https://example.com/ada --pointer` is run with no `dir`
- **THEN** it exits 2 and writes nothing

### Requirement: Saying which workspace is used
`technes workspace` SHALL report the workspace that a verb run in the same place would use: its `root`, `found_by` (`flag`, `env`, `marker` or `pointer`), the `pointer` followed when there was one, its `format` and its `person`.

It SHALL also report `claims`, saying how the claims would be looked up:
- `given_by`: `--claims`, `TECHNES_CLAIMS`, `particulars` or `none`;
- `root`, when the claims are in a directory;
- `url` and `token` (`true` or `false`), when they are reached over HTTP;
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
- **WHEN** `TECHNES_CLAIMS` is `https://host/particulars` and `TECHNES_CLAIMS_TOKEN` is set
- **THEN** `claims` is `{"given_by":"TECHNES_CLAIMS","url":"https://host/particulars","token":true}`, no request is made, and the token appears nowhere in the output

### Requirement: Writing a pointer
`technes workspace pointer [dir] [--at <dir>] [--force]` SHALL write a `.technes` pointer in `--at` (default: the current directory) naming a workspace that exists: `dir` if given, otherwise the one that would be used now. The path SHALL be relative when the workspace is at or below the pointer's directory, and absolute otherwise, and the result SHALL say which as `{"pointer", "root", "target", "relative"}`. The text output SHALL say that an absolute pointer is specific to this machine. Writing a pointer that names the same workspace SHALL change nothing and succeed. It SHALL refuse with exit 2, writing nothing:
- when the pointer's directory has a `technes.yaml` of any kind;
- when it is at or below a workspace's root;
- when it holds a pointer naming another workspace, unless `--force` is given, naming `--force`;
- when `--at` isn't a directory.

#### Scenario: A pointer at a repository's root
- **WHEN** `technes workspace pointer practice` is run at a repository's root
- **THEN** `./.technes` contains `practice`, the result has `relative` true, and a verb run in a subdirectory finds the workspace through it

#### Scenario: A workspace outside the tree
- **WHEN** the workspace isn't at or below the pointer's directory
- **THEN** the path written is absolute, `relative` is false, and the text says the pointer is specific to this machine

#### Scenario: A pointer inside a skill version
- **WHEN** `technes workspace pointer --at skills/search-web/v1/search-web` is run
- **THEN** it exits 2, nothing is written, and the version's digest is unchanged

#### Scenario: A pointer naming another workspace
- **WHEN** `.technes` already names another workspace and `--force` isn't given
- **THEN** it exits 2, the file is unchanged, and the message names `--force`
