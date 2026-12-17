## MODIFIED Requirements

### Requirement: Serving needs --mcp
`technes serve` SHALL refuse to start without `--mcp` or `--api`, as a usage error that names both, before it looks for a workspace. It SHALL also refuse, the same way:
- `--api` without `--http`;
- `--http-token-file` without `--http`.

There SHALL be no `mcp` verb.

#### Scenario: serve is run alone
- **WHEN** `technes serve` is run, with or without `--trial`
- **THEN** it exits 2, the error names `--mcp` and `--api`, and nothing is written to standard output

#### Scenario: REST on stdio
- **WHEN** `technes serve --api` is run without `--http`
- **THEN** it exits 2 and the error names `--http`

#### Scenario: The old verb is run
- **WHEN** `technes mcp` is run
- **THEN** it exits 2 as an unknown verb
