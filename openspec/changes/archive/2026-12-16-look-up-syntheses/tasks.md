## 1. Code

- [x] 1.1 Look up an id that begins `syn_`, in the exact form of a particulars synthesis id, as a claim id is.
- [x] 1.2 Say "Synthesis recorded by" for a synthesis in `show`, "that synthesis" or "those reasons" in `stale`, and name both forms in the message for a reference that isn't looked up.

## 2. Tests

- [x] 2.1 A version resting on a retracted synthesis is stale, with its reason, through `show` and through `lineage`.
- [x] 2.2 A malformed `syn_` reference is not passed to a command.

## 3. Docs

- [x] 3.1 SPEC-FEEDBACK #46: what the tool does now; the item stays open.

## 4. Verify

- [x] 4.1 `go vet`, `go test ./...`, golangci-lint, and `openspec validate look-up-syntheses --strict`.
- [x] 4.2 Against particulars 0.26.0 in a scratch workspace: a skill resting on a retracted synthesis is reported with its reason.
