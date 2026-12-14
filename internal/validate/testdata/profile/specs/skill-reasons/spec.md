# skill-reasons Specification

## Purpose

Gives each skill a way back to its reasons: the claims it rests on and the episodes it was drawn from, named by reference so the skill can be traced to what was learned and what happened.

## Requirements

### Requirement: A skill names its reasons in technes.yaml
A conforming skill SHALL carry a `technes.yaml` file at its root. The file SHALL list, under `rests_on`, references to the claims the skill relies on, and under `drawn_from`, references to records of what happened that it was learned from. Either list MAY be empty, written `[]`, but the file and both lists SHALL be present. An entry SHALL NOT be empty or only white space, and a list SHOULD NOT have the same entry twice.

#### Scenario: A skill's reasons are read
- **WHEN** a reader opens a conforming skill's `technes.yaml`
- **THEN** it finds `rests_on` and `drawn_from`, each a list of references

#### Scenario: A declared skill has no technes.yaml
- **WHEN** a validator checks a skill that declares the profile but has no `technes.yaml` at its root
- **THEN** it reports the skill as not conforming

#### Scenario: An entry is blank
- **WHEN** `rests_on` has an entry that is only spaces
- **THEN** a validator reports a breach

#### Scenario: An entry is repeated
- **WHEN** `rests_on` names the same claim twice, and nothing else is wrong
- **THEN** a validator may warn, and the skill is valid

### Requirement: Reasons are references, never copies
Each entry in `rests_on` and `drawn_from` SHALL be a reference, a URI or identifier naming a claim or an episode. The file SHALL NOT carry a claim's statement, an episode's content, or a quote from either.

#### Scenario: A writer records a reason
- **WHEN** a harness records that a skill rests on a claim
- **THEN** `technes.yaml` gains the claim's reference and nothing of its content

### Requirement: A skill points at claims, not at a basis
The profile SHALL NOT describe `rests_on` as a skill's basis or evidence in the particulars sense. A skill is a procedure, not a claim. The rules of thumb it follows are claims, and each carries its own basis.

#### Scenario: The relationship is described
- **WHEN** the README explains `rests_on`
- **THEN** it says that the skill points at the claims it follows, informally, and that a claim's evidence is its own `basis`

### Requirement: drawn_from names records of what happened
Each entry in `drawn_from` SHALL name a record of something that happened, in whatever form that record is kept. An entry SHALL NOT be required to name an object of any particular format. A writer SHALL NOT use `drawn_from` for a document, a belief or anything else that is not a record of a happening; what a skill relies on from such a source is a claim, named in `rests_on`.

#### Scenario: A skill is learned in a conversation with no episode
- **WHEN** a harness with no episodes workspace writes a skill learned in a conversation that has a URL
- **THEN** it may name the conversation's URL in `drawn_from`

#### Scenario: A skill is learned from a failed run
- **WHEN** a harness writes a skill after a CI run failed
- **THEN** it may name the run's URL in `drawn_from`

#### Scenario: A step comes from a manual
- **WHEN** a harness takes a step of a skill from a tool's manual
- **THEN** the manual is not named in `drawn_from`, and what the harness relies on from it is a claim named in `rests_on`

#### Scenario: A validator meets a URL
- **WHEN** a validator checks a `drawn_from` entry that is the URL of a conversation
- **THEN** it treats the entry as opaque and does not report it for not being an episode of any format

### Requirement: The better record is preferred
Where a writer can name more than one record of the same happening, the README SHALL say that it SHOULD name the one that says when the thing happened and whose record it is, and that is likely to last.

#### Scenario: A conversation has a URL and an episode
- **WHEN** a writer can name both a conversation's URL and a record of it that gives its time and its standpoint
- **THEN** it names the record that gives them

### Requirement: A reference grants no access
A writer SHALL NOT put in `technes.yaml` a reference that gives whoever holds it access to what it names, such as a share link, a signed URL or a URL containing a credential. This SHALL apply to `rests_on`, `drawn_from` and `adapted_from` alike. A validator MAY warn about a reference that looks as if it grants access. It SHALL NOT report one as a breach, and SHALL NOT repeat the reference in the warning.

#### Scenario: A conversation has a share link
- **WHEN** a writer has both a share link to a conversation, which opens it for anyone, and a URL that asks the reader to sign in
- **THEN** it does not write the share link, and may write the other

#### Scenario: Only a link that grants access exists
- **WHEN** the only URL a writer has for a record grants access to it
- **THEN** it writes an identifier that names the record without opening it, or leaves the entry out

#### Scenario: A URL has a password in it
- **WHEN** an entry of `drawn_from` is a URL with a user name and a password in it
- **THEN** a validator may warn, giving the field and the entry's place and not the URL, and the skill is valid
