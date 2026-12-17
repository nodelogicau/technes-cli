## MODIFIED Requirements

### Requirement: Who found a reason is apart from who approved the skill
`technes show <skill|version>` SHALL give the version's reasons and the decision about it under separate headings. Each claim SHALL be shown with who recorded it, when that is known, and, when more than one claims workspace was asked, the workspaces that hold it. The decision SHALL be shown with whose act it was, when, and under which policy if any. When there is no decision it SHALL say that the person hasn't decided. JSON SHALL hold them as `reasons` and `decision`.

#### Scenario: A harness recorded the claim and the person approved the skill
- **WHEN** a claim was recorded by Ada with Claude, and Ada alone made the skill `standing`
- **THEN** the reason is shown as recorded by Ada with Claude, and the decision as Ada's own

#### Scenario: Nobody has decided
- **WHEN** a version is on `trial` by a harness's act
- **THEN** `show` says that the harness put it on trial and that the person hasn't decided

#### Scenario: The reason is in one of several workspaces
- **WHEN** `--claims` names `ical4j-knowledge` and `particulars-personal`, and a reason is held only in `ical4j-knowledge`
- **THEN** the reason is shown as recorded by its recorder, in `ical4j-knowledge`
