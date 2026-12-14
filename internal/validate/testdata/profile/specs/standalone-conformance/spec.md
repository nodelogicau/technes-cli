# standalone-conformance Specification

## Purpose

Makes the profile implementable from its README and the Agent Skills specification alone, with every mention of particulars and episodes informative.

## Requirements

### Requirement: The profile needs no other format's implementation
An implementation SHALL be able to write, read and validate conforming skills and a technes workspace without implementing or running particulars or episodes. References in `rests_on` and `drawn_from` SHALL be opaque to a validator.

#### Scenario: A validator checks references it cannot resolve
- **WHEN** a validator with no access to any claim or episode workspace checks a conforming skill
- **THEN** it validates the skill's structure and does not fail it for unresolved references

### Requirement: Text about the family is informative
The README SHALL mark as informative every statement about how particulars or episodes are used with technes, and SHALL place no requirement on an implementation of either format.

#### Scenario: A reader looks for normative coupling
- **WHEN** the README is searched for MUST or SHALL statements about particulars or episodes objects
- **THEN** none is found outside sections marked informative

### Requirement: The profile does not change Agent Skills or MCP
The README SHALL define no Agent Skills field, no MCP method and no change to either. Serving technes skills over MCP SHALL use the MCP Skills extension as published.

#### Scenario: A host without technes reads a skill
- **WHEN** a host that knows nothing of technes loads a conforming skill over the MCP Skills extension
- **THEN** it loads as an ordinary skill
