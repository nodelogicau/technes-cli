# Decisions

## Purpose
How a person decides about a version of a skill: `technes decide` shows it with its reasons at a terminal and records the answer as the person's own act.

## Requirements

### Requirement: Only a person at a terminal decides
`technes decide [version]` SHALL refuse unless standard input and standard output are a terminal, and SHALL have no option that gives the answer. The act it writes SHALL have the workspace's `person` as `source.author`, and neither `harness`, `model` nor `policy`.

#### Scenario: A harness runs it
- **WHEN** `technes decide search-web/v1` is run by a program with no terminal
- **THEN** it exits 2 and writes nothing

#### Scenario: The person makes a skill standing
- **WHEN** the person types `standing` at the prompt
- **THEN** the act is written, and `technes show search-web` says that they approved it, and when

### Requirement: The person sees what they decide about
Before it asks, `decide` SHALL show the person whose decision it records, the version's instructions or how its files differ from those of the version it supersedes, its other files by name, who drafted it, its reasons, and its present standing. When a reason has been withdrawn it SHALL say so before anything else. When a reason couldn't be checked it SHALL say that too.

#### Scenario: The reason was withdrawn before the decision
- **WHEN** the only claim a version rests on is retracted, and the person then runs `decide` on it
- **THEN** the retraction is the first thing shown, above the question

#### Scenario: The files change while they are shown
- **WHEN** a file of the version changes after it was shown and before the person answers
- **THEN** no act is written, because the files are not those the person saw

### Requirement: Doing nothing is an answer
`decide` SHALL take a standing only when it is typed in full, and SHALL write nothing for any other answer. Without a version it SHALL go through those with no decision and those standing on a withdrawn reason.

#### Scenario: The person presses return
- **WHEN** the person gives an empty answer
- **THEN** no act is written, and the next version is shown
