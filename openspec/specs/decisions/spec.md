# Decisions

## Purpose
How a person decides about a version of a skill: `technes decide` shows it with its reasons at a terminal, or a view shows it in the conversation, and the answer is recorded as the person's own act.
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

### Requirement: A person decides in an app view
`decide_ask_answer`, called from the decision view, SHALL write an act only for a standing the person chose there, with a state that `decide_ask_open` issued in the same process for the view. The act SHALL be the one `decide` would write: the workspace's `person` as `source.author`, and neither `harness`, `model` nor `policy`. It SHALL write nothing if the version's files, its latest act, the workspace's person, or the message built from the records have changed since the view was opened.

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

### Requirement: The decision message is built from records alone
The message that `decide` prints and `decide_ask_open` returns SHALL be built by one function from the workspace's files and what `particulars` gives, and SHALL contain nothing that a model supplied. Text from a record SHALL be quoted, with control and format characters made visible, and the view SHALL show it as text only.

#### Scenario: The same version at the terminal and in the view
- **WHEN** `decide` and `decide_ask_open` are run on the same version with the same records
- **THEN** their messages are the same

#### Scenario: A reason contains markup
- **WHEN** a retraction's reason contains HTML or a line that looks like the tool's own
- **THEN** the view shows it as text, quoted, and it changes nothing about the layout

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

