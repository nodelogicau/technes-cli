# skill-versions Specification

## Purpose

Keeps each version of a skill fixed, so that what a person approved and what a reason was attached to is what runs, and records how one version replaces another.

## Requirements

### Requirement: A version's files never change
Once a version of a skill is written, none of its files SHALL change, including `SKILL.md` and `technes.yaml`. A change to a skill's instructions, files or reasons SHALL be written as a new version. A version is written once it is in a history that others read or build on; until then whoever wrote it MAY change it.

#### Scenario: A harness improves a skill
- **WHEN** a harness revises the steps of a skill it wrote
- **THEN** it writes a new version and leaves the existing version's files as they were

#### Scenario: A new reason is found
- **WHEN** a claim newly supports an existing skill
- **THEN** the claim is added in a new version's `technes.yaml`, not to the existing version

#### Scenario: A draft is revised on its branch
- **WHEN** a harness revises a version that is only on its own branch
- **THEN** it may change the version's files, and corrects or drops its own acts that name the old digest

### Requirement: A new version names the version it supersedes
Every version of a skill after the first SHALL name the version before it, under the same name, in `technes.yaml` under `supersedes`, by reference, and SHALL name no other version of its own name. A version that replaces nothing SHALL have no `supersedes`.

#### Scenario: A version's lineage is walked
- **WHEN** a reader follows `supersedes` from the newest version of a skill
- **THEN** it reaches each earlier version of that skill in turn, and every version of another skill that any of them superseded, and ends at versions with no `supersedes`

#### Scenario: A version is reached by two routes
- **WHEN** two skills that were split from one version are later merged, and a reader walks the lineage of the result
- **THEN** it reports the version they were split from once

### Requirement: A version may supersede versions of other skills
A version that replaces a skill of another name SHALL name the version it replaces under `supersedes`, by reference. It SHALL name at most one version of each other skill. A first version MAY supersede versions of other skills, and SHALL NOT supersede a version of its own name.

#### Scenario: A skill is renamed
- **WHEN** a writer renames `search-web`, whose newest version is `v3`, to `web-search`
- **THEN** `web-search/v1` names `search-web/v3` under `supersedes`, and the files of `search-web` are unchanged

#### Scenario: Two skills are merged into a new one
- **WHEN** a writer replaces `search-web` and `search-news` with a new skill `search`
- **THEN** `search/v1` names one version of each under `supersedes`

#### Scenario: One skill is merged into another
- **WHEN** a writer folds `search-news/v2` into `search-web`, whose newest version is `v3`
- **THEN** `search-web/v4` names both `search-web/v3` and `search-news/v2` under `supersedes`

#### Scenario: A skill is split
- **WHEN** a writer replaces `search/v2` with two skills, `search-web` and `search-news`
- **THEN** the first version of each names `search/v2` under `supersedes`

#### Scenario: A first version names its own skill
- **WHEN** a validator checks a `v1` whose `supersedes` names a version of the same skill
- **THEN** it reports the version as not conforming

### Requirement: supersedes holds one reference or a list
`supersedes` SHALL be a single version reference when it names one version, and a list when it names two or more. A list SHALL NOT have fewer than two entries or name a version twice.

#### Scenario: One version is superseded
- **WHEN** a version replaces exactly one other
- **THEN** its `supersedes` is a string

#### Scenario: A list of one
- **WHEN** a validator checks a `supersedes` that is a list with one entry
- **THEN** it reports the version as not conforming

### Requirement: Superseding passes nothing on
Superseding a version SHALL NOT change its standing, and SHALL NOT give the new version any standing. The entries in a superseded version's `rests_on` and `drawn_from` SHALL NOT count as reasons of the version that supersedes it. This SHALL hold within a name and across names.

#### Scenario: A standing skill is renamed
- **WHEN** `search-web/v3` is `standing` and a harness writes `web-search/v1` superseding it
- **THEN** `search-web/v3` is still `standing`, and `web-search/v1` has no standing until an act gives it one

#### Scenario: A superseded version's claim is retracted
- **WHEN** a claim named by a superseded version, and not by the version that superseded it, is retracted
- **THEN** the superseded version is stale and the newer one is not

### Requirement: A superseded version is in the workspace
In a workspace, every version named under `supersedes` SHALL be present in that workspace, and a validator SHALL report one that is not. A validator given a skill's own directory SHALL check it on its own, wherever the directory lies. It SHALL check the form of its `supersedes`, and SHALL report a version it cannot look up as unresolved rather than as not conforming.

#### Scenario: A superseded version is missing from its workspace
- **WHEN** a validator checks a workspace in which `v2` names a `v1` that is not there
- **THEN** it reports the missing version as an error

#### Scenario: A copied skill is checked on its own
- **WHEN** a validator checks a skill directory that is in no workspace and whose `supersedes` names a version it cannot look up
- **THEN** it reports the reference as unresolved and does not fail the skill for it

#### Scenario: A skill in a workspace is checked by its own path
- **WHEN** a validator is given the directory of a version inside a workspace, and not the workspace
- **THEN** its verdict is the one it would give for a copy of that directory elsewhere

### Requirement: A version is identified by its path and content
A version SHALL be identified by the skill's path together with a digest of its files, so that two versions of a skill with the same `name` are distinguishable. The digest SHALL cover every file under the version's directory at any depth, hidden files included, except files named exactly `.DS_Store`, `Thumbs.db` or `desktop.ini`. Those are not part of the version: a reader SHALL NOT serve or use them, and a validator SHOULD warn about one.

#### Scenario: Two versions share a name
- **WHEN** a reader compares two versions of a skill whose `SKILL.md` carry the same `name`
- **THEN** their identifiers differ

#### Scenario: A desktop adds a file
- **WHEN** a version is `standing`, and looking at it leaves a `.DS_Store` in its directory
- **THEN** its digest is unchanged, it is still `standing`, and the workspace is valid

#### Scenario: A script leaves compiled code
- **WHEN** running a version's script leaves a `__pycache__` with files in its directory
- **THEN** a validator reports a breach for an act that names the version, until the directory is deleted

#### Scenario: A hidden file is added
- **WHEN** a file `.config` is added to a version that an act names
- **THEN** a validator reports a breach, and the act gives the files there no standing

### Requirement: A version holds only regular files
A version SHALL hold only directories and regular files, and the path of each file SHALL be valid UTF-8 with no line feed. Paths SHALL be compared as they are, without normalising. A version that breaks this is a breach, has no digest, and is matched by no version reference.

#### Scenario: A version holds a link
- **WHEN** a version that an act names holds a symbolic link
- **THEN** a validator reports the link as a breach, and the act gives the version no standing

#### Scenario: One name is written in two ways
- **WHEN** two copies of a skill differ only in that `café.md` is composed in one and decomposed in the other
- **THEN** their digests differ

### Requirement: Skills in a workspace are kept as versions
Every `SKILL.md` under a workspace's `skills/` SHALL be at `skills/<name>/v<n>/<name>/SKILL.md`, or deeper inside such a version, where it is one of the version's files. A validator SHALL report any other as a breach. Any other file outside a version is not part of the profile: it SHALL NOT be a breach, and a validator SHOULD warn about it unless its name, or that of a directory under `skills/` that holds it, begins with a dot.

#### Scenario: A skill is not in a version
- **WHEN** a workspace has `skills/search-web/SKILL.md`
- **THEN** a validator reports a breach that names the file

#### Scenario: A note lies beside the skills
- **WHEN** a workspace has `skills/README.md` and `skills/.gitkeep`
- **THEN** the workspace is valid, and a validator may warn about the first and not the second

#### Scenario: A version holds an example skill
- **WHEN** a version has a file `examples/hello/SKILL.md` that doesn't declare the profile
- **THEN** the workspace is valid, and the example is not a version

### Requirement: A lineage stops at files that were changed
A reader that gives a version's lineage SHALL NOT follow a reference whose digest is not that of the files at its path, and SHALL say that it stopped there.

#### Scenario: Two versions name each other
- **WHEN** a version was changed after another named it, so that each names the other in `supersedes`
- **THEN** a reader's walk from either one ends, and a validator reports the reference that doesn't match
