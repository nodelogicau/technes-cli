## ADDED Requirements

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
