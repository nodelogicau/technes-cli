# CLI Interface

## Purpose
What the verbs have in common: JSON output, exit codes, how the workspace is found, who a harness's act is by, and that no verb runs git.
## Requirements
### Requirement: JSON on every verb
Every verb except `decide` and `serve` SHALL accept `--json`. On success it SHALL write one JSON object to standard output. On failure it SHALL write `{"error": {"code": <string>, "message": <string>}}` to standard error and nothing to standard output, except that a failed check SHALL still write its report.

#### Scenario: A verb fails
- **WHEN** `technes show no-such-skill --json` is run
- **THEN** standard output is empty, and standard error holds one JSON object with `error.code` and `error.message`

#### Scenario: A workspace isn't valid
- **WHEN** `technes validate --json` finds a breach
- **THEN** the report is on standard output and the exit code is 4

#### Scenario: The server is asked for JSON
- **WHEN** `technes serve --mcp --json` is run
- **THEN** it exits 2 without serving

### Requirement: Exit codes
The CLI SHALL exit 0 on success, 1 on a runtime error or when validation can give no verdict, 2 on a usage error or a refused write, 3 when what was named isn't found, 4 when `validate` or `index --check` fails, and 5 when there is no workspace.

#### Scenario: Staleness is found
- **WHEN** `technes stale` finds a version whose reason was withdrawn
- **THEN** it exits 0

#### Scenario: No workspace
- **WHEN** `technes list` is run outside any workspace, with no `--workspace` and no `TECHNES_WORKSPACE`
- **THEN** it exits 5

### Requirement: Finding the workspace
The workspace SHALL be the one given by `--workspace`, then by `TECHNES_WORKSPACE`, then found by searching from the current directory upward. In each directory the search SHALL take a `technes.yaml` that has a `workspace` key, and failing that a `.technes` pointer, before going on to the parent. A `technes.yaml` without that key SHALL be passed over. A pointer's first line that is neither blank nor a comment SHALL be the path of the workspace, relative to the pointer's directory or absolute. `--workspace` and `TECHNES_WORKSPACE` MAY name a directory that holds a pointer. A pointer SHALL be followed one hop. When the flag, the variable or a pointer names a directory that isn't a workspace, the verb SHALL exit 5, naming it and what named it, and SHALL NOT search further. A verb other than `validate` SHALL refuse a workspace whose `format` is not `technes/0.1`, naming the version.

#### Scenario: Run from inside a skill
- **WHEN** `technes list` is run in `skills/search-web/v1/search-web/`
- **THEN** the skill's own `technes.yaml` is passed over and the workspace above it is used

#### Scenario: A pointer at a repository's root
- **WHEN** `technes list` is run in `repo/src/`, and `repo/.technes` contains `practice`
- **THEN** the workspace at `repo/practice` is used

#### Scenario: A workspace beside a pointer
- **WHEN** a directory has both a workspace `technes.yaml` and a `.technes` naming another workspace
- **THEN** the directory's own workspace is used

#### Scenario: A pointer names no workspace
- **WHEN** the nearest `.technes` names a directory with no workspace, and a directory further up is a workspace
- **THEN** the verb exits 5, naming the pointer

#### Scenario: A pointer names a pointer
- **WHEN** a `.technes` names a directory that holds only another `.technes`
- **THEN** the verb exits 5

### Requirement: Who a harness's act is by
`draft`, `trial` and `retire` SHALL take `--author`, `--harness` and `--model`, falling back to `TECHNES_AUTHOR`, `TECHNES_HARNESS` and `TECHNES_MODEL`. They SHALL refuse to write without a harness, and SHALL name `decide` as the way for a person to act. For `draft` the refusal SHALL name `decide` with a directory.

#### Scenario: No harness is given
- **WHEN** `technes retire search-web/v1` is run with an author and no harness
- **THEN** it exits 2 and writes nothing, because an act without a harness could be taken for the person's own

#### Scenario: A person tries to draft
- **WHEN** `technes draft ./search-web --no-claims --no-episodes` is run with no harness
- **THEN** it exits 2 and writes nothing, and the message says that a person records a skill they wrote with `technes decide` and its path

### Requirement: No git operations
No verb SHALL run git or change `.git`.

#### Scenario: A draft in a git repository
- **WHEN** `technes draft` writes a version in a workspace that is a git repository
- **THEN** the files are written and nothing is staged or committed

