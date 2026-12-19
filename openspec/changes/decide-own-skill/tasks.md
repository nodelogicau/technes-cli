## 1. Store

- [ ] 1.1 Give `store.DraftRequest` a standing and a check, as `ActRequest` has. `draft` passes `drafted`, and its behaviour doesn't change.
- [ ] 1.2 Add a preview that puts the next version together in the system's temporary directory, checks it with the validator as a proposed version, and gives its files, digest and version. It leaves nothing in the workspace.
- [ ] 1.3 Test that the preview's digest equals that of the version then written, and that a changed file, reason or predecessor changes it.

## 2. Decide

- [ ] 2.1 Tell a directory from a version by how it is written, with the hint for a directory named without `./`, and Windows paths.
- [ ] 2.2 Share the reason flags and their checks between `draft` and `decide`, and refuse them without a directory.
- [ ] 2.3 Build the message from the preview, with the lines of design decision 5, and offer `standing`, `trial` and `drafted`.
- [ ] 2.4 Write after the answer only if the digest and the person are those shown. After `drafted`, name the command that decides later.
- [ ] 2.5 Update `decide`'s help, and `draft`'s refusal without a harness.

## 3. Reading

- [ ] 3.1 Say "drafted it" for a person's `drafted` act that is the first about the files, wherever `practice.Decided` is used.

## 4. Tests

- [ ] 4.1 One test for each scenario of `decisions`, `cli-interface` and `reading`.

## 5. Docs

- [ ] 5.1 README: under *The person decides*, recording a skill you wrote, and that every answer is a decision, `drafted` included.
- [ ] 5.2 The `technes` skill and its installed copy, with a check in `skills/skills_test.go`.

## 6. Verify

- [ ] 6.1 `go vet`, `go test ./...`, golangci-lint, `make cross`, and `openspec validate decide-own-skill --strict`.
- [ ] 6.2 At a real terminal: record a first and a second version of a skill, press return once, and run `technes validate` after each.
