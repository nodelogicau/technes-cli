## 1. Giving several workspaces

- [ ] 1.1 Make `--claims` a string slice in `internal/cli/root.go`, and split `TECHNES_CLAIMS` with `filepath.SplitList`; the flag replaces the variable.
- [ ] 1.2 Update the flag's help text on every verb that takes it (`stale`, `show`, `lineage`, `decide`, `serve`).

## 2. Looking up

- [ ] 2.1 Give `claims.Lookup` a list of workspaces, each with its root, its id from `particulars workspace --json`, and its own sticky failure; drop a workspace whose root was already given.
- [ ] 2.2 Ask every workspace about each id in parallel, in a bounded pool, keeping the `show`-to-`lineage` fallback once per command.
- [ ] 2.3 Write the combining rule of design decision 4 as one function, and add `found_in` to `Reason`, present only when more than one workspace was asked.
- [ ] 2.4 Word the exit-3 and exit-5 messages for several workspaces, leaving the one-workspace wording as it is.

## 3. Output

- [ ] 3.1 In `internal/practice/text.go`, word a disagreement in `stale`: retracted in which workspaces, and where it still stands.
- [ ] 3.2 In `show`, add the workspace after who recorded a reason when several were asked.
- [ ] 3.3 Name a workspace that couldn't be used in the summary of what couldn't be checked.

## 4. Tests

- [ ] 4.1 Unit-test the combining rule with every row of the table in design decision 4.
- [ ] 4.2 Test a claim found only in the second workspace, a workspace with no `dkf.yaml`, a clone that hasn't seen the retraction, and the same report for either order, with a fake `particulars` as the existing tests use.
- [ ] 4.3 Test that the output with one workspace is unchanged, byte for byte, against the existing golden cases.
- [ ] 4.4 Run the scenarios end to end against particulars 0.26.0 with two real workspaces, one a copy of the other.

## 5. Docs and the other changes

- [ ] 5.1 Update the README's section on where claims are looked up, with an example of two `--claims` and of `TECHNES_CLAIMS` as a list.
- [ ] 5.2 Update the `technes` skill and its installed copy if they name `--claims`.
- [ ] 5.3 Add to `SPEC-FEEDBACK.md`: technes/0.1 doesn't say what "withdrawn by whoever keeps it" means when copies disagree; technes-cli reads it as any copy. List it beside the question of a qualified claim reference.
- [ ] 5.4 If `add-workspace-pointer` has landed, make `claims` in `technes workspace` a list, each entry with `given_by`, `root`, `id` and `note`; otherwise note in that change that it should report a list.
