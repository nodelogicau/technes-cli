# skill-staleness Specification

## Purpose

Lets a skill whose reason has been withdrawn come back to the person as a breakdown, rather than carrying on unnoticed the way a habit outlives its reason.

## Requirements

### Requirement: A retracted reason makes a skill stale
A reader that can resolve a skill's `rests_on` references SHALL report the skill version as stale when any claim it names has been retracted.

#### Scenario: A claim is retracted
- **WHEN** a claim named in a version's `rests_on` is retracted in the claim's workspace
- **THEN** a reader that resolves it reports the version as stale, naming the retracted claim

### Requirement: Staleness is reported, not acted on
Staleness SHALL NOT change a version's standing. A reader SHALL report it; changing standing remains an act under the standing rules.

#### Scenario: A standing skill goes stale
- **WHEN** a version whose standing is `standing` becomes stale
- **THEN** its standing is still `standing` until an act changes it, and the staleness is surfaced to the person

### Requirement: A missing source is not staleness
A reader SHALL NOT report a version as stale because a reference in `drawn_from` or `rests_on` cannot be resolved, or because an episode's source is no longer available. It SHALL report such a reference as unresolved.

#### Scenario: An episode's source is gone
- **WHEN** an episode named in `drawn_from` reports that its source is no longer available
- **THEN** the version is not stale, and the reference is reported as unresolved or unavailable
