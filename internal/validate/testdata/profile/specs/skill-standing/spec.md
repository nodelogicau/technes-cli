# skill-standing Specification

## Purpose

Records whether a skill is drafted, on trial, standing practice or retired, and keeps the step to standing practice with the person, following the family's rule of avowal over attribution.

## Requirements

### Requirement: Standing is kept outside the skill
A skill's standing SHALL be recorded in a technes workspace, not in the skill's files. Changing a skill's standing SHALL NOT change any file of the skill. A skill's `technes.yaml` SHALL NOT have a `standing` key.

#### Scenario: A skill is listed
- **WHEN** a skill's standing changes to standing practice
- **THEN** a record is added to the workspace and the skill's digests are unchanged

#### Scenario: A skill claims a standing
- **WHEN** a skill's `technes.yaml` has `standing: standing`
- **THEN** a validator reports a breach, and the key gives the version no standing

### Requirement: Standing changes by appended acts
Standing SHALL be a sequence of acts, each naming the skill version, the new standing (`drafted`, `trial`, `standing` or `retired`), who performed it, and when. Once an act is written it SHALL NOT be edited or removed. An act is written once it is in a history that others read or build on; until then whoever wrote it MAY correct or drop it. A version's current standing SHALL be that of its latest valid act, where a version's acts are those that name both its path and the digest of the files there, and each act's validity is decided in order, against the valid acts before it.

#### Scenario: A version's history is read
- **WHEN** a reader lists the acts for a skill version
- **THEN** it sees every change of standing in order, with its author and time

#### Scenario: The latest act is invalid
- **WHEN** the latest act for a version is invalid
- **THEN** the version's current standing is that of the latest valid act before it

#### Scenario: Two branches are merged
- **WHEN** one branch holds the person's `standing` act for a version, another holds a harness's later `retired` act for it that names no policy, and the two are merged
- **THEN** the `retired` act is invalid, the version is `standing`, and the workspace is still valid

#### Scenario: An act is corrected on its branch
- **WHEN** a harness finds a wrong digest in an act it wrote on a branch that nobody else has used
- **THEN** it may correct or drop the act before the branch is merged

#### Scenario: A version is renumbered before a merge
- **WHEN** a branch renumbers its `v3` to `v4`, and the person had made `v3` `standing` there by their own act
- **THEN** that act is dropped, and `v4` is not `standing` until the person decides again

### Requirement: Standing practice is the person's act
An act that makes a version `standing` SHALL be performed by the person the harness works for, or under a policy that person set, and SHALL name which. A harness SHALL NOT make a version `standing` on its own initiative.

#### Scenario: A harness tries to list its own draft
- **WHEN** a harness writes a `standing` act with no person as author and no policy named
- **THEN** a validator reports the act as invalid

#### Scenario: A person's policy lists a skill
- **WHEN** a person has set a policy under which skills on trial for a period become standing, and a skill meets it
- **THEN** the act names the policy, and the harness may write it

### Requirement: A harness may draft and try a skill
A harness SHALL be allowed to write `drafted`, `trial` and `retired` acts for versions it wrote, as long as no act by the person or under their policy has been made for that version. It SHALL NOT write one on its own initiative for a version it did not write, and MAY when the person asks. A version is a harness's own when the `source` of its first act has the same `harness` as its own act would, and the same `author` or none in both. Where that can't be told, the harness SHALL treat the version as not its own. This is a rule for writers: a validator SHALL NOT report an act for breaking it, and the act is valid.

#### Scenario: A harness writes a new skill
- **WHEN** a harness writes a new skill version
- **THEN** it may record it as `drafted`, then `trial`, without the person's act

#### Scenario: A trial fails
- **WHEN** a harness wrote a version, put it on `trial`, and finds that it doesn't work
- **THEN** it may write a `retired` act for it without the person's act or a policy

#### Scenario: A harness returns in a new session
- **WHEN** the first act of an undecided version names the same `harness` and `author` as a harness would now write
- **THEN** that harness may write a `trial` or `retired` act for it

#### Scenario: Another harness retires an undecided version
- **WHEN** one harness drafted a version the person has not decided about, and another writes a `retired` act for it
- **THEN** the act is valid, the version is `retired`, and a validator reports nothing about who wrote the version

#### Scenario: A harness meets a version it did not write
- **WHEN** a harness finds fault with an undecided version whose first act names another harness
- **THEN** it tells the person, and writes a `retired` act only if they ask

### Requirement: What the person decided, only the person changes
Once a version has a valid act performed by the person, or under a policy that person set, every later act for that version SHALL also be performed by the person or under a policy that person set, and SHALL name which. A harness SHALL NOT retire, demote or return to use such a version on its own initiative. A validator SHALL report any other later act as invalid, naming it and the latest decision before it.

#### Scenario: A harness retires a standing skill
- **WHEN** a version is `standing` by the person's act, and a harness writes a `retired` act for it that names no policy
- **THEN** a validator reports the act as invalid, and the version is still `standing`

#### Scenario: A harness demotes a standing skill
- **WHEN** a version is `standing` under a policy, and a harness writes a `trial` or `drafted` act for it that names no policy
- **THEN** a validator reports the act as invalid, and the version is still `standing`

#### Scenario: A harness revives a skill the person retired
- **WHEN** the person has retired a version, and a harness writes a `trial` act for it that names no policy
- **THEN** a validator reports the act as invalid, and the version is still `retired`

#### Scenario: The person retires a standing skill
- **WHEN** the person writes a `retired` act for a version that is `standing`
- **THEN** the act is valid and the version is `retired`

#### Scenario: A policy retires a stale skill
- **WHEN** the person has set a policy under which a stale skill is retired, and a harness writes a `retired` act for a stale version that names the policy
- **THEN** the act is valid and the version is `retired`

#### Scenario: A standing skill fails in use
- **WHEN** a harness finds that a `standing` version no longer works
- **THEN** it can report this to the person, and write a new version and put it on `trial`, without any act on the standing version

#### Scenario: Several decisions came before
- **WHEN** the person put a version on `trial` and then made it `standing`, and a harness writes a `retired` act for it that names no policy
- **THEN** the report names the `standing` act as the decision it follows

### Requirement: A workspace records one person's practice
A technes workspace SHALL record the standing practice of one person, named by `person` in its `technes.yaml`. `person` SHALL name an individual, and SHALL NOT name a team, an organisation, a role or a harness. A version's standing in one workspace SHALL NOT be read as its standing for anyone else.

#### Scenario: Two people use the same skill
- **WHEN** two people each have a workspace holding the same skill, and one makes it `standing`
- **THEN** it is `standing` in that person's workspace, and its standing in the other is unchanged

#### Scenario: A team adopts a skill
- **WHEN** a person has set a policy under which skills their team adopts become standing for them, and the team adopts one
- **THEN** a `standing` act in that person's workspace names the policy, and is valid

#### Scenario: A team adopts a skill and a member has no such policy
- **WHEN** a team adopts a skill, and a member has set no policy about it
- **THEN** the skill isn't `standing` in that member's workspace until they make it so

### Requirement: Anyone else is bound as a harness is
Anyone who writes to a workspace and is not its person SHALL be bound by the rules that bind a harness. They MAY write `drafted`, `trial` and `retired` acts for versions they wrote that the person has not decided about. They SHALL NOT make a version `standing`, or change the standing of a version the person has decided about, except under a policy that person set. Someone who performs an act by hand SHALL be its `author`, and the act SHALL NOT need a `harness`.

#### Scenario: A colleague retires a standing skill
- **WHEN** a version is `standing` by the person's act, and a colleague writes a `retired` act for it under their own name that names no policy
- **THEN** a validator reports the act as invalid, and the version is still `standing`

#### Scenario: A colleague contributes a skill
- **WHEN** a colleague writes a new version in the person's workspace and puts it on `trial`
- **THEN** the act is valid, and making the version `standing` remains the person's decision

#### Scenario: A colleague acts by hand
- **WHEN** a colleague puts a version they wrote on `trial` with a button, and the act has them as `author` and no `harness`
- **THEN** the act is valid, and it is not the person's decision

### Requirement: The person of a workspace does not change
Once a workspace holds an act, a writer SHALL NOT change its `person`. Someone who takes over another person's skills SHALL do so in a workspace of their own, bringing the skills in as new versions.

#### Scenario: A workspace is handed over
- **WHEN** one person takes over the work of another, along with their skills
- **THEN** they bring the skills into a workspace whose `person` is themselves, where the skills have no standing until they decide

#### Scenario: The person's URI changes
- **WHEN** the person's account is renamed, so that they have a new URI
- **THEN** the workspace's `person` stays as it was, and their later acts use it as their `author`

#### Scenario: person is edited after a decision
- **WHEN** `person` is changed in a workspace where the previous person made a version `standing` by their own act
- **THEN** a validator reports that act as invalid

### Requirement: Retiring keeps the trace
A `retired` act SHALL leave the version's files, its `technes.yaml` and its earlier acts in place. Retirement sets a skill aside; it SHALL NOT delete it.

#### Scenario: A retired skill is looked up
- **WHEN** a reader looks up a retired version
- **THEN** it finds the files, the reasons and every act, with the latest act `retired`

### Requirement: An invalid act has no effect and is no breach
An act that its author was not allowed to write SHALL be invalid: it SHALL NOT change a version's standing or bind any later act. It SHALL stay in the workspace, and a reader that gives the version's history SHALL mark it. A validator SHALL report it as a warning, and SHALL NOT report the workspace as not valid because of it.

#### Scenario: A workspace holds an invalid act
- **WHEN** a validator checks a workspace whose only fault is a harness's `retired` act that followed the person's decision
- **THEN** it warns about the act, and the workspace is valid

#### Scenario: A harness approves its own version
- **WHEN** a harness writes a `standing` act that names no policy, and a reader lists standing practice
- **THEN** the version is not in the list, and a validator warns about the act

### Requirement: A file that is not a well-formed act does not count
A file under `acts/` that does not have the form of an act, is not at the path its id derives, has a `timestamp` more than 24 hours later than now, or has an id minted two or more months after the current month SHALL NOT be treated as an act. A validator SHALL report it as a breach. It MAY be removed at any time, and SHALL NOT be corrected in place once it is shared. An index rebuild SHALL NOT write the segment of a month that holds such a file. A file or directory under `acts/` whose name begins with a dot SHALL be passed over: it is neither an act, nor a breach, nor counted.

#### Scenario: An act has no timestamp
- **WHEN** the newest file about a version has `standing: retired` and no `timestamp`
- **THEN** a validator reports a breach, and the version's standing is that of its latest valid act

#### Scenario: A malformed file is removed
- **WHEN** a malformed file has been reported and is removed
- **THEN** the workspace is valid again, and no version's standing has changed

#### Scenario: A clock was a year ahead
- **WHEN** a `standing` act has a `timestamp` a year from now, and the person writes a `retired` act for the same version today
- **THEN** the version is `retired`, and a validator reports the first act as a breach

#### Scenario: An empty acts directory is kept in git
- **WHEN** a new workspace has `acts/.gitkeep` and no acts
- **THEN** the workspace is valid

#### Scenario: A sealed month has a file the system added
- **WHEN** a sealed month's directory holds its acts and a `.DS_Store`
- **THEN** the number of files compared with its `count` leaves out the `.DS_Store`

#### Scenario: An act has the wrong file extension
- **WHEN** `acts/2026-12/` holds an act saved with the extension `.yml`
- **THEN** a validator reports a breach that names the file

### Requirement: Standing is for the files it was given to
An act SHALL give standing only to the files whose digest it names. When the files at a version's path no longer have that digest, the act SHALL give them no standing and bind no later act about them, and a validator SHALL report a breach. A reader SHALL NOT present those files as having the standing the act gave.

#### Scenario: A standing version is edited
- **WHEN** a version is `standing` and one of its files is then changed
- **THEN** a reader reports the files there as having no standing, and a validator reports the act as naming other files

#### Scenario: The files are restored
- **WHEN** the changed file is put back as it was
- **THEN** the version is `standing` again and the workspace is valid

#### Scenario: An edited version is put on trial
- **WHEN** a harness changes a `standing` version's files and writes a `trial` act with the new digest
- **THEN** the version is on `trial`, is not `standing`, and the breach is still reported

### Requirement: One standing version is chosen by number
A reader that offers only one of several `standing` versions of a skill SHALL offer the one with the highest version number.

#### Scenario: Two versions are standing
- **WHEN** `v1` and `v2` of a skill are `standing`, and `v1` was made so later
- **THEN** a reader that offers one offers `v2`

### Requirement: An act says whose it is without ambiguity
An act's `source` SHALL have at least one of `author` and `harness`, MAY have `model`, and SHALL have no other key. `author`, `harness` and `model` SHALL NOT be fields of the act itself. `model` SHALL NOT be there without `harness`. `author`, `harness`, `model` and `policy` SHALL each be a string that is not blank when present. A file that breaks any of these SHALL NOT be treated as an act. Any other field the profile does not define SHALL be ignored, and a validator SHOULD warn about it. A writer SHALL write `harness` on every act that no individual performed by hand.

#### Scenario: harness is misspelt
- **WHEN** a `standing` act's `source` has the person as `author` and `harnes: claude`
- **THEN** a validator reports a breach, and the version is not `standing`

#### Scenario: harness is outside source
- **WHEN** a `standing` act's `source` has only the person as `author`, and the act has `harness: claude` beside `source`
- **THEN** a validator reports a breach, and the version is not `standing`

#### Scenario: A model is named without a harness
- **WHEN** a `standing` act's `source` has the person as `author`, a `model` and no `harness`
- **THEN** a validator reports a breach, and the version is not `standing`

#### Scenario: harness is empty
- **WHEN** an act's `source` has `harness: ""`
- **THEN** a validator reports a breach, and the file is not an act

#### Scenario: An act carries a note
- **WHEN** a `retired` act has a field `note` that says why the trial failed
- **THEN** the act counts, and a validator may warn about the field

#### Scenario: policy is misspelt
- **WHEN** a harness writes a `standing` act that has `polcy` where `policy` was meant
- **THEN** the act is invalid, and the version is not `standing`
