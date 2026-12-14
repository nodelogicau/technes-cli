# Skill Writing

## Purpose
What a harness writes: `technes draft`, `trial` and `retire`, the reasons a draft must give or decline, and what a harness is refused.

## Requirements

### Requirement: A draft is the next version of a skill
`technes draft <dir>` SHALL copy the skill in `<dir>` to `skills/<name>/v<n>/<name>/`, where `<n>` is one more than the highest there is, write its `technes.yaml`, and write a `drafted` act by the harness. For a version after `v1` it SHALL name the one before in `supersedes`, with its digest. It SHALL leave out `.DS_Store`, `Thumbs.db` and `desktop.ini`, and SHALL refuse a source directory that has a `technes.yaml`.

#### Scenario: A second version
- **WHEN** a harness drafts `search-web` in a workspace that has `search-web/v1`
- **THEN** the files are at `skills/search-web/v2/search-web/`, `supersedes` names `v1` with the digest of its files, and `v1` and its standing are as they were

#### Scenario: The skill doesn't declare the profile
- **WHEN** the `SKILL.md` in `<dir>` has no `technes` key in its `metadata`
- **THEN** the draft is refused with the lines to add, and `<dir>` is unchanged

### Requirement: Reasons are given or declined
`draft` SHALL take `--rests-on` and `--drawn-from`, each any number of times, and `--adapted-from`. It SHALL refuse unless there is a `--rests-on` or `--no-claims`, and a `--drawn-from` or `--no-episodes`.

#### Scenario: Reasons are forgotten
- **WHEN** a harness drafts a skill without `--rests-on` or `--no-claims`
- **THEN** it exits 2 and says that an empty list has to be asked for

### Requirement: A draft that isn't valid is not written
`draft` SHALL check the new version and its act with the validator before they are in place, and SHALL leave the workspace as it was when there is a breach.

#### Scenario: The skill is too long in the description
- **WHEN** the skill's `description` is longer than Agent Skills allows
- **THEN** the breach is reported, the exit code is 2, and no file was added

### Requirement: A harness sets the standing of its own versions only
`technes trial <version>` and `technes retire <version>` SHALL write an act by the harness. Each SHALL refuse a version that has a valid decision. Each SHALL refuse a version whose first act has another `harness` or `author`, unless `--on-request` says that the person asked for it. Neither SHALL write a `standing` act, and no verb SHALL write an act that names a `policy`.

#### Scenario: A harness retires what the person approved
- **WHEN** a harness runs `technes retire search-web/v1 --on-request`, and the person has made that version `standing`
- **THEN** it exits 2, names the person's act, and points to `decide`

#### Scenario: A harness tries its own draft
- **WHEN** the harness that drafted `search-web/v2` runs `technes trial search-web/v2`, and the person hasn't decided about it
- **THEN** a `trial` act is written, and the version's standing is `trial`
