## MODIFIED Requirements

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
