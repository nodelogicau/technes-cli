## MODIFIED Requirements

### Requirement: The skill teaches giving reasons honestly
The skill SHALL tell its reader:
- that `--rests-on` names a statement the steps depend on, which can be withdrawn, and `--drawn-from` names a record of what happened, such as a run, a pull request or an episode;
- where `particulars` is available, to search the claims for what each new or changed step rests on, and when none states it, to record the rule of thumb as a claim first, and cite the claim's id;
- that an earlier version's reasons don't support a new step;
- where it isn't, to cite the URL of a place that states the rule, such as an issue comment, a document or a commit message, and that `technes stale` can't check such a URL and will count it as unchecked;
- to use `--no-claims` or `--no-episodes` only when nothing states the reason or records the occasion, and to tell the person that the reason isn't recorded;
- never to invent a reason, cite one the steps don't depend on, or cite a URL that grants access, such as one with a token in it.

#### Scenario: No particulars
- **WHEN** a reader following the skill drafts a skill whose rule is stated in an issue comment, and `particulars` isn't installed
- **THEN** it passes that comment's URL with `--rests-on`, and tells the person that `technes stale` can't check it

#### Scenario: Nothing states the rule
- **WHEN** the rule is stated nowhere
- **THEN** a reader following the skill drafts with `--no-claims`, and tells the person the reason isn't recorded

#### Scenario: The rule is already a claim
- **WHEN** the person corrects a step and a recorded claim already states why
- **THEN** a reader following the skill finds that claim and cites it, and doesn't record a second one
