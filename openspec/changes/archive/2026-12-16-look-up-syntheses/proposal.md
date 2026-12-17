## Why

A skill can rest on a synthesis as well as a claim: in particulars a synthesis
reconciles claims, has an id that begins `syn_`, and can be retracted in the same
way. `technes` looks up only ids that begin `clm_`, so a skill that rests on a
retracted synthesis is reported as unchecked, never as stale (SPEC-FEEDBACK #46).
Since particulars 0.26.0, `particulars show` answers a synthesis id with its
retraction, so nothing stops `technes` from looking one up.

## What Changes

- **A synthesis id is looked up** exactly as a claim id is, through `particulars
  show`, falling back to `lineage` with an older particulars. Any other reference is
  still never passed to a command.
- **The text names what was withdrawn.** `show` says "Synthesis recorded by" for a
  synthesis, and `stale` says that the skill rests on "that synthesis", or on
  "those reasons" when both kinds were withdrawn.
- **The message for a reference that isn't looked up** names both forms.
- No format change. Whether the profile's text should say that a skill may rest on
  a synthesis stays open in SPEC-FEEDBACK #46, for a later version.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `staleness`: which references are looked up through particulars.

## Impact

- `internal/claims/claims.go`: the id pattern and two messages.
- `internal/cli/read.go` and `internal/practice/text.go`: the wording, by kind.
- Tests in `internal/cli/read_test.go`.
- `SPEC-FEEDBACK.md` #46: what the tool does now.
