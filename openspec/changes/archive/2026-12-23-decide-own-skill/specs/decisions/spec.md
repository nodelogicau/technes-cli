## MODIFIED Requirements

### Requirement: Only a person at a terminal decides
`technes decide [version | dir]` SHALL refuse unless standard input and standard output are a terminal, and SHALL have no option that gives the answer. The act it writes SHALL have the workspace's `person` as `source.author`, and neither `harness`, `model` nor `policy`.

#### Scenario: A harness runs it
- **WHEN** `technes decide search-web/v1` is run by a program with no terminal
- **THEN** it exits 2 and writes nothing

#### Scenario: A harness runs it on a directory
- **WHEN** `technes decide ./search-web --no-claims --no-episodes` is run by a program with no terminal
- **THEN** it exits 2, and no version and no act is written

#### Scenario: The person makes a skill standing
- **WHEN** the person types `standing` at the prompt
- **THEN** the act is written, and `technes show search-web` says that they approved it, and when

### Requirement: The decision message is built from records alone
The message that `decide` prints and `decide_ask_open` returns SHALL be built by one function from the workspace's files and what `particulars` gives, and SHALL contain nothing that a model supplied in any other way. For `decide <dir>` the files of the directory, and the references given with it, SHALL take the place of the version's files and reasons, and what a reference says SHALL still come from `particulars` alone. Text from a record SHALL be quoted, with control and format characters made visible, and the view SHALL show it as text only.

#### Scenario: The same version at the terminal and in the view
- **WHEN** `decide` and `decide_ask_open` are run on the same version with the same records
- **THEN** their messages are the same

#### Scenario: A reason contains markup
- **WHEN** a retraction's reason contains HTML or a line that looks like the tool's own
- **THEN** the view shows it as text, quoted, and it changes nothing about the layout

#### Scenario: A reason given on the command line
- **WHEN** `technes decide ./renew-cert --rests-on clm_1 --no-episodes` is run, and `particulars` can't find `clm_1`
- **THEN** the message gives the reference and says that it couldn't be checked, and says nothing of what it states

## ADDED Requirements

### Requirement: The person decides about a skill they wrote
`technes decide <dir>` SHALL take an ordinary skill directory and ask for the standing of the version it would become, offering `standing`, `trial` and `drafted`. On one of those typed in full it SHALL write the skill as the next version of its name, as `draft` does, with one act of that standing by the person. For any other answer it SHALL write nothing. It SHALL refuse every directory that `draft` refuses, and SHALL report a breach before it asks.

#### Scenario: A first version made standing
- **WHEN** the person runs `technes decide ./renew-cert --no-claims --no-episodes` and types `standing`
- **THEN** the files are at `skills/renew-cert/v1/renew-cert/`, its one act is `standing` with the person as author and no harness, and `./renew-cert` is unchanged

#### Scenario: A later version
- **WHEN** the workspace has `renew-cert/v1`, which the person has decided about, and they run `technes decide ./renew-cert` with its reasons
- **THEN** they are shown what changed since `v1`, and after an answer `v2` names `v1` in `supersedes` with its digest

#### Scenario: The person presses return
- **WHEN** the person gives an empty answer, or types `retired`
- **THEN** no version and no act is written, and nothing is left in the workspace

#### Scenario: The skill isn't valid
- **WHEN** the skill's `description` is longer than Agent Skills allows
- **THEN** the breach is reported, nothing is asked, and it exits 2

### Requirement: A directory is told from a version by how it is written
`decide` SHALL take its argument as a directory when it is an absolute path, is `.` or `..`, or begins with `./` or `../`, and otherwise as a version. When there is no such version and a directory of that name exists, the error SHALL say to write it with `./`.

#### Scenario: A version and a directory have the same name
- **WHEN** the current directory holds `search-web/v1/`, the workspace has `search-web/v1`, and `technes decide search-web/v1` is run
- **THEN** it asks about the version in the workspace

#### Scenario: The path has no dot
- **WHEN** `technes decide search-web` is run beside a directory `search-web`, with no such version
- **THEN** it exits 3, and the message names `./search-web`

### Requirement: The person's own skill has its reasons given or declined
With a directory, `decide` SHALL take `--rests-on`, `--no-claims`, `--drawn-from`, `--no-episodes` and `--adapted-from` under the rules of `draft`, and SHALL check them before it shows anything. Without a directory it SHALL refuse them.

#### Scenario: Reasons are forgotten
- **WHEN** the person runs `technes decide ./renew-cert` with no reason flags
- **THEN** it exits 2, says that an empty list has to be asked for, and asks for no standing

#### Scenario: Reasons given for a version in place
- **WHEN** `technes decide renew-cert/v1 --rests-on clm_1` is run
- **THEN** it exits 2, because a version's reasons never change

### Requirement: What is written is what the person was shown
After the answer, `decide <dir>` SHALL write only if the version it would write has the digest of the one shown, and the workspace names the same person. It SHALL put nothing in the workspace before the answer.

#### Scenario: The skill is edited while it is shown
- **WHEN** a file in the directory changes after it was shown and before the person answers
- **THEN** nothing is written, and the message says that the files changed

#### Scenario: A harness drafts the same skill meanwhile
- **WHEN** another version of the skill is drafted after the question is shown and before the person answers
- **THEN** nothing is written, because the version would supersede one that they weren't told of

### Requirement: The person is told what deciding about their own skill means
Before it asks, `decide <dir>` SHALL show what it shows for a version, except that in place of who drafted it, it SHALL name the version this would be and the directory, and say that the person is recorded as having written it and that a harness's skill is for the harness to draft. It SHALL say what each of the three answers does, without offering `retired` or calling one of them setting the version back, and that **Not now** adds no version. It SHALL say that each answer, `drafted` included, is the person's decision, after which no harness can change that version's standing. After `drafted` it SHALL give the command that decides about the version later.

#### Scenario: The person leaves it drafted
- **WHEN** the person types `drafted`
- **THEN** the closing line names `technes decide renew-cert/v1`, and a later `technes trial renew-cert/v1` by a harness is refused, even with `--on-request`

#### Scenario: It would take the place of a version in use
- **WHEN** `renew-cert/v1` is the person's standing practice and they run `technes decide ./renew-cert` with its reasons
- **THEN** the message says that making `v2` standing puts it in use in place of `v1`, as it does for a version in the workspace

#### Scenario: A reason was already withdrawn
- **WHEN** the person gives `--rests-on` with a claim that was retracted
- **THEN** the retraction is the first thing shown, above the question
