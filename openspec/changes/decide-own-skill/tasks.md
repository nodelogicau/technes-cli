## 1. Store

- [ ] 1.1 Give `store.DraftRequest` a standing and a check, as `ActRequest` has. `draft`, at the command line and over MCP, passes `drafted`, and its behaviour doesn't change.
- [ ] 1.2 Have `store.Preview` also return the version, its files and the workspace as it was read with the version in place. `dry_run` gives what it gives now.
- [ ] 1.3 Test that a changed file, reason or predecessor changes the preview's digest, and that with a standing of `standing` or `trial` the version written still has the digest that was previewed.

## 2. The message

- [ ] 2.1 Split `practice.Reader.Message` into finding a version with its files, and building the message from them. The tests of the terminal and the view pass unchanged.
- [ ] 2.2 Build the message for a directory over the preview's workspace, with the differences of design decision 5 and three choices.
- [ ] 2.3 Tell a person's `drafted` act that is the first about the files as a draft: in `practice.Decided`, and once in the message.

## 3. Decide

- [ ] 3.1 Tell a directory from a version by how it is written, with the hint for a directory named without `./`, and Windows paths.
- [ ] 3.2 Share the reason flags and their checks between `draft` and `decide`, and refuse them without a directory.
- [ ] 3.3 Show the message for a directory and ask for `standing`, `trial` or `drafted`.
- [ ] 3.4 Write after the answer only if the digest and the person are those shown. After `drafted`, name the command that decides later.
- [ ] 3.5 Update `decide`'s help, and `draft`'s refusal without a harness.

## 4. MCP

- [ ] 4.1 Say in the `draft` tool's description, and in short in the server's instructions, what to do with a skill that the person wrote. No tool, argument, result or refusal changes.

## 5. Tests

- [ ] 5.1 One test for each scenario of `decisions`, `cli-interface`, `reading` and `mcp-server`.

## 6. Docs

- [ ] 6.1 README: under *The person decides*, recording a skill you wrote, and that every answer is a decision, `drafted` included. Add the directory to the table of verbs.
- [ ] 6.2 The `technes` skill and its installed copy, within 10,000 bytes, with a check in `skills/skills_test.go`.

## 7. Verify

- [ ] 7.1 `go vet`, `go test ./...`, golangci-lint, `make cross`, `make bundle`, and `openspec validate decide-own-skill --strict`.
- [ ] 7.2 At a real terminal: record a first and a second version of a skill, press return once, and run `technes validate` after each.
- [ ] 7.3 Run the `keep/` scenarios of technes-bench on this build and on `main`, and record both results here.
