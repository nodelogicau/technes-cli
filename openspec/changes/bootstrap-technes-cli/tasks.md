## 1. Before building

- [ ] 1.1 With the maintainer's agreement, propose in `particulars-cli` a verb that gives one claim
  whole as JSON, its source and retraction included (design D5).
- [x] 1.2 Once `v0.1` is tagged in technes, check that `testdata/profile` is the tagged text.

## 2. The CLI contract

- [ ] 2.1 cobra root, global flags, JSON output and error codes, following `episodes-cli`.
- [ ] 2.2 Move `validate` to it, with exit codes 4 and 1. Update `docs/validator.md`.
- [ ] 2.3 Find the workspace. Stamp the version in the Makefile, and add `version`.

## 3. Writing

- [ ] 3.1 Open `internal/validate` to the rest of the tool: versions, acts, digests and standing.
- [ ] 3.2 `internal/store`: lock, atomic writes, ids, months, sealing.
- [ ] 3.3 `init`.
- [ ] 3.4 `index` and `index --check`.
- [ ] 3.5 `draft`, checked by the validator before it is in place.
- [ ] 3.6 `trial` and `retire`, with each refusal.

## 4. Reading

- [ ] 4.1 `list`.
- [ ] 4.2 `show` and `show --history`.

## 5. Staleness

- [ ] 5.1 Look a claim up through `particulars`: with the new verb, with `lineage`, and without the
  command. Tests use a stand-in for the command.
- [ ] 5.2 `stale`, text and JSON, in the fixed order.

## 6. Deciding

- [ ] 6.1 `decide`, tested with a pseudo-terminal, with each refusal.

## 7. The server

- [ ] 7.1 Skills over MCP, adapted from `particulars-cli/internal/mcp/skills.go` for versions with
  many files.
- [ ] 7.2 Instructions, `staleness` and `show`.

## 8. Verify

- [ ] 8.1 A test for each scenario in these specs.
- [ ] 8.2 Everything the tool writes is valid to its own validator, with no warning.
- [ ] 8.3 Run the `technes-trial` workspace through `list`, `show` and `stale`.
- [ ] 8.4 Questions the profile left open, added to `SPEC-FEEDBACK.md`.
- [ ] 8.5 README: each verb, what `decide` doesn't prove, and how to connect Claude Code.
