## 1. Finding the workspace

- [x] 1.1 Adapt episodes-cli's pointer reading and following into `internal/store`, with an origin comment: first non-blank, non-comment line, relative to the pointer's directory, one hop
- [x] 1.2 Make `Find` check each directory for a workspace `technes.yaml` and then a `.technes`, let `--workspace` and `TECHNES_WORKSPACE` name a pointer's directory, and return how the workspace was found and the pointer followed
- [x] 1.3 Exit 5 when the flag, the variable or a pointer names no workspace, naming it and what named it; update the `--workspace` help

## 2. Writing a pointer

- [x] 2.1 Add a store function that writes `.technes` relative or absolute, leaves the same target alone, and refuses another without force
- [x] 2.2 Refuse, with exit 2, a pointer directory that has a `technes.yaml` of any kind or is at or below a workspace's root, and an `--at` that isn't a directory
- [x] 2.3 Add `technes workspace pointer [dir] [--at D] [--force]` with the result `{pointer, root, target, relative}` and the note on an absolute path
- [x] 2.4 Add `--pointer` to `init`, refusing it without a `dir` other than the current directory

## 3. Saying which workspace is used

- [x] 3.1 In `internal/claims`, ask `particulars workspace --json`, run in the workspace's root, for its `root`, giving a note in `stale`'s words when the command is missing or finds nothing
- [x] 3.2 Add `technes workspace` with `root`, `found_by`, `pointer`, `format`, `person` and `claims`, in JSON and as a few lines of text, exiting 0 when claims aren't found

## 4. Tests

- [x] 4.1 One test for each scenario of `cli-interface` "Finding the workspace" and of `workspace`, using the particulars stand-in for the claims scenarios
- [x] 4.2 Test that a refused pointer leaves a version's digest and the workspace unchanged

## 5. Docs and skill

- [x] 5.1 README: `workspace`, `workspace pointer` and `init --pointer` in the verb table, and pointers and the claims lookup in the section on finding the workspace
- [x] 5.2 `skills/technes/SKILL.md`: how the workspace is found, and `technes workspace` to check it, kept in step by the skill test; reinstall `.claude/skills/technes/SKILL.md` and check it
- [x] 5.3 Run `go test ./...`, golangci-lint, `GOOS=windows go vet` and `make cross`
