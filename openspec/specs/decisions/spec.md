# Decisions

## Purpose
How a person decides about a version of a skill: `technes decide` shows it with its reasons at a terminal, or a view shows it in the conversation, and the answer is recorded as the person's own act.
## Requirements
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

### Requirement: A person decides in an app view
`decide_ask_answer`, called from the decision view, SHALL write an act only for a standing the person chose there, with a state that `decide_ask_open` issued in the same process for the view, in whichever session of that process either was called. The act SHALL be the one `decide` would write: the workspace's `person` as `source.author`, and neither `harness`, `model` nor `policy`. It SHALL write nothing if the version's files, its latest act, the workspace's person, or the message built from the records have changed since the view was opened.

#### Scenario: The person makes a version standing in the view
- **WHEN** the view shows `search-web/v2` and the person presses **Make v2 standing**
- **THEN** a `standing` act is written with the person as author and no harness, and `technes show search-web` says that they approved it

#### Scenario: The person chooses Not now
- **WHEN** the person presses **Not now**
- **THEN** nothing is written, and the view says so

#### Scenario: A claim is retracted while the view is open
- **WHEN** a claim the version rests on is retracted after the view opened and before the person answers
- **THEN** nothing is written, and the view says that what it showed has changed and to look again

#### Scenario: A state from another process is given
- **WHEN** `decide_ask_answer` is called with a state that the running server didn't issue, or one issued for another purpose
- **THEN** it is refused and nothing is written

#### Scenario: The answer comes in another session
- **WHEN** a server over HTTP that asks issued a state in one session, and `decide_ask_answer` is called with it in another session of the same server that declares the extension
- **THEN** the person's act is written, as it would be in the first session

#### Scenario: The server restarted while the view was open
- **WHEN** the server stops and starts again after the view opened, and the person then answers
- **THEN** nothing is written, and the view offers to look again

#### Scenario: A state is used twice
- **WHEN** `decide_ask_answer` wrote an act, and is called again with the same state
- **THEN** it is refused and no second act is written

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

### Requirement: The decision message keeps reasons and decisions apart
The message SHALL say what was withdrawn before anything else: the claim's words, who withdrew it and when, its reason and kind, and what replaced it, quoted. That covers the version and, when it is another, the skill's standing version in use. It SHALL say how many of the version's reasons were withdrawn, how many stand and how many couldn't be checked, and SHALL NOT call a version groundless while a reason stands. It SHALL give the reasons, each with who recorded it and with what, apart from who decided, and SHALL name a harness only as the drafter or the one that put a version on trial. It SHALL NOT recommend a standing. It SHALL say what each choice does, including that **Not now** changes nothing, that a version kept while it rests on a withdrawn reason is still reported, and which version is then the standing practice, since a version made standing doesn't change the standing of another.

#### Scenario: One reason of two was withdrawn
- **WHEN** the person is asked about a standing version that rests on two claims, one retracted as a defect
- **THEN** the message opens with "1 of 2 reasons was withdrawn" and the retraction's reason, and names the reason that stands

#### Scenario: A version that takes the place of a stale one
- **WHEN** the person is asked about `v2`, and the only reason for the standing `v1` was withdrawn
- **THEN** the message opens with that withdrawal, and says that making `v2` standing puts it in use in place of `v1`, which keeps its own standing and is reported until they retire it

#### Scenario: Who recorded and who decided
- **WHEN** a version's claim was recorded by the person with `claude`, and the person approved the version
- **THEN** `claude` appears with the claim, and the lines that say who decided name the person alone

#### Scenario: Nothing was withdrawn and one reason couldn't be checked
- **WHEN** `particulars` can't find one of two claims, and the other stands
- **THEN** the message has no withdrawal block and says that one reason couldn't be checked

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

