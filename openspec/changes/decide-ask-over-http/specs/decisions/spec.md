## MODIFIED Requirements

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
