## ADDED Requirements

### Requirement: A first act is not told as a return
Where the text output tells of a person's decision that gave the standing `drafted`, it SHALL say that they drafted the version when that act is the first about its files, and that they set it back to drafted otherwise.

#### Scenario: The person wrote the version
- **WHEN** the only act about `renew-cert/v1` is the person's own, with the standing `drafted`
- **THEN** `technes show renew-cert/v1` says that they drafted it, and not that they set it back

#### Scenario: The person set a trial back
- **WHEN** a harness drafted a version and put it on trial, and the person then answered `drafted`
- **THEN** `technes show` says that the person set it back to drafted
