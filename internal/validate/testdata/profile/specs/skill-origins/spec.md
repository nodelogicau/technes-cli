# skill-origins Specification

## Purpose

Lets a version say what it was copied or adapted from without replacing it, so that a skill that came from elsewhere keeps a way back to its source while the workspace's own lineage stays complete.

## Requirements

### Requirement: A version names what it was adapted from
A version copied or adapted from a skill that it does not replace SHALL name that skill in `technes.yaml` under `adapted_from`, by reference. The reference SHALL be a URI or identifier, opaque to a validator, and MAY end in `@sha256:` and the version digest of the original's files. `adapted_from` SHALL be a string when it names one original and a list when it names two or more, and SHALL be absent when there is none. A validator SHALL NOT check an entry against the workspace, even one in the form of a version reference. A version SHOULD NOT name the same version in `adapted_from` and in `supersedes`.

#### Scenario: A skill is copied from a repository
- **WHEN** a writer brings in a skill from a public repository
- **THEN** the new version's `adapted_from` names it by URL, with the digest of the files that were copied

#### Scenario: A skill is made from two others
- **WHEN** a writer makes a skill from parts of two published skills
- **THEN** `adapted_from` is a list naming both

#### Scenario: A skill is based on another in the same workspace
- **WHEN** a writer bases a new skill on `search-web/v3`, which stays in use
- **THEN** the new skill names `search-web/v3` under `adapted_from` and not under `supersedes`

#### Scenario: A validator meets an origin it cannot reach
- **WHEN** a validator checks a version whose `adapted_from` cannot be resolved
- **THEN** it does not report the version as not conforming

#### Scenario: An origin looks like a version that isn't here
- **WHEN** a version's `adapted_from` is a version reference whose path is not in the workspace
- **THEN** a validator does not report it, and the workspace is valid

#### Scenario: A version is both replaced and adapted
- **WHEN** a version has the same version reference in `supersedes` and in `adapted_from`
- **THEN** a validator warns about it, and the workspace is valid

### Requirement: A skill brought in is a new version
A skill brought into a workspace from outside SHALL be written as a new version under the workspace's own numbering, with the declaration and a `technes.yaml` of its own. The original's `supersedes` SHALL NOT be carried over. The original's `rests_on` and `drawn_from` entries SHALL be carried over only where the new version relies on them.

#### Scenario: An ordinary Agent Skill is brought in
- **WHEN** a writer brings in a skill that does not declare technes
- **THEN** it is written as a version that declares technes, has a `technes.yaml`, and names the original under `adapted_from`

#### Scenario: A technes skill with a history is brought in
- **WHEN** a writer brings in version 3 of a technes skill under a name the workspace does not have
- **THEN** it is written as `v1` with no `supersedes`, and names the original under `adapted_from`

#### Scenario: The name is already taken
- **WHEN** a writer brings in a skill to replace the workspace's own skill of the same name, whose newest version is `v2`
- **THEN** it is written as `v3`, which names `v2` under `supersedes` and the original under `adapted_from`

### Requirement: Nothing comes with a skill brought in
A version with an `adapted_from` SHALL have no standing until an act in this workspace gives it one, whatever standing the original had elsewhere. A change to the original, or its disappearance, SHALL NOT change the version or be reported as staleness.

#### Scenario: The original was standing practice elsewhere
- **WHEN** a skill that was `standing` in another workspace is brought into this one
- **THEN** it has no standing here until an act gives it one

#### Scenario: The original is updated
- **WHEN** the original of an adapted version gains a newer version
- **THEN** the adapted version is unchanged and is not stale, and taking in the update is a new version that names the newer original under `adapted_from`

### Requirement: Lineage shows where a skill came from
A reader that gives a version's lineage SHALL give the `adapted_from` of every version it reaches.

#### Scenario: A later version's origin is asked for
- **WHEN** `v1` of a skill was adapted from a published skill, `v2` supersedes it and has no `adapted_from`, and a reader gives the lineage of `v2`
- **THEN** the lineage shows the published skill as what `v1` was adapted from
