## MODIFIED Requirements

### Requirement: Standing skills are served
`technes serve --mcp` SHALL serve over standard input and output, through the MCP Skills extension, the highest-numbered `standing` version of each skill at `skill://standing/<name>/SKILL.md`, with its other files beside it and a digest for each. With `--trial` it SHALL also serve versions on trial, at `skill://<skill path>/SKILL.md`. It SHALL NOT serve a version whose files aren't those its standing is for, or a file that isn't part of the version.

#### Scenario: A host lists skills
- **WHEN** `search-web/v1` is `standing` and `v2` is on `trial`
- **THEN** only `v1` is listed, at `skill://standing/search-web/SKILL.md`, and the version digest can be worked out from the digests given

#### Scenario: The files changed under the server
- **WHEN** a file of a `standing` version is changed while the server runs
- **THEN** the version is no longer served

## ADDED Requirements

### Requirement: Serving needs --mcp
`technes serve` SHALL refuse to start without `--mcp`, as a usage error that names `--mcp`, before it looks for a workspace. There SHALL be no `mcp` verb.

#### Scenario: serve is run alone
- **WHEN** `technes serve` is run, with or without `--trial`
- **THEN** it exits 2, the error names `--mcp`, and nothing is written to standard output

#### Scenario: The old verb is run
- **WHEN** `technes mcp` is run
- **THEN** it exits 2 as an unknown verb
