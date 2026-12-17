# MCP Server

## Purpose
Serving skills that are standing practice to a harness with `technes serve --mcp`, telling the model about withdrawn reasons, and changing nothing.

## Requirements

### Requirement: Standing skills are served
`technes serve --mcp` SHALL serve over standard input and output, through the MCP Skills extension, the highest-numbered `standing` version of each skill at `skill://standing/<name>/SKILL.md`, with its other files beside it and a digest for each. With `--trial` it SHALL also serve versions on trial, at `skill://<skill path>/SKILL.md`. It SHALL NOT serve a version whose files aren't those its standing is for, or a file that isn't part of the version.

#### Scenario: A host lists skills
- **WHEN** `search-web/v1` is `standing` and `v2` is on `trial`
- **THEN** only `v1` is listed, at `skill://standing/search-web/SKILL.md`, and the version digest can be worked out from the digests given

#### Scenario: The files changed under the server
- **WHEN** a file of a `standing` version is changed while the server runs
- **THEN** the version is no longer served

### Requirement: Served files are the files approved
The server SHALL serve each file byte for byte. It SHALL NOT add a warning, a standing or anything else to a served skill.

#### Scenario: A stale skill is read
- **WHEN** a host reads the `SKILL.md` of a stale version
- **THEN** it gets the bytes the person approved

### Requirement: Withdrawn reasons reach the model without being asked for
The server's instructions SHALL name each stale version it serves before anything else in them, in the order `stale` reports it. They SHALL ask the model to tell the person, opening with the withdrawn reason, and SHALL say that keeping, changing or retiring the skill is the person's decision. A stale version SHALL still be served.

#### Scenario: A session starts
- **WHEN** a client connects and one `standing` skill rests on a retracted claim
- **THEN** the instructions begin with that claim and why it was withdrawn, and then name the skill

#### Scenario: Nothing is stale
- **WHEN** no served version is stale and two references couldn't be checked
- **THEN** the instructions say that nothing was found withdrawn and that two reasons couldn't be checked

### Requirement: The tools read and don't write
The server SHALL offer a `staleness` tool and a `show` tool, whose results equal the JSON of `technes stale` and `technes show --history`, worked out at each call. It SHALL offer no tool that writes a version or an act.

#### Scenario: A claim is retracted during a session
- **WHEN** a claim is retracted after the client connected, and the model calls `staleness`
- **THEN** the result includes the skill that rests on it

#### Scenario: The model is asked to approve a skill
- **WHEN** the person tells the model to make a skill standing
- **THEN** no tool does it, and the instructions say that the person runs `technes decide`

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
