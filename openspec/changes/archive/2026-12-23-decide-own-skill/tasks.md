## 1. Store

- [x] 1.1 Give `store.DraftRequest` a standing and a check, as `ActRequest` has. `draft`, at the command line and over MCP, passes `drafted`, and its behaviour doesn't change.
- [x] 1.2 Have `store.Preview` also return the version, its files and the workspace as it was read with the version in place. `dry_run` gives what it gives now.
- [x] 1.3 Test that a changed file, reason or predecessor changes the preview's digest, and that with a standing of `standing` or `trial` the version written still has the digest that was previewed.

## 2. The message

- [x] 2.1 Split `practice.Reader.Message` into finding a version with its files, and building the message from them. The tests of the terminal and the view pass unchanged.
- [x] 2.2 Build the message for a directory over the preview's workspace, with the differences of design decision 5 and three choices.
- [x] 2.3 Tell a person's `drafted` act that is the first about the files as a draft: in `practice.Decided`, and once in the message.

## 3. Decide

- [x] 3.1 Tell a directory from a version by how it is written, with the hint for a directory named without `./`, and Windows paths.
- [x] 3.2 Share the reason flags and their checks between `draft` and `decide`, and refuse them without a directory.
- [x] 3.3 Show the message for a directory and ask for `standing`, `trial` or `drafted`.
- [x] 3.4 Write after the answer only if the digest and the person are those shown. After `drafted`, name the command that decides later.
- [x] 3.5 Update `decide`'s help, and `draft`'s refusal without a harness.

## 4. MCP

- [x] 4.1 Say in the `draft` tool's description, and in short in the server's instructions, what to do with a skill that the person wrote. No tool, argument, result or refusal changes.

## 5. Tests

- [x] 5.1 One test for each scenario of `decisions`, `cli-interface`, `reading` and `mcp-server`.

## 6. Docs

- [x] 6.1 README: under *The person decides*, recording a skill you wrote, and that every answer is a decision, `drafted` included. Add the directory to the table of verbs.
- [x] 6.2 The `technes` skill and its installed copy, within 10,000 bytes, with a check in `skills/skills_test.go`.

## 7. Verify

- [x] 7.1 `go vet`, `go test ./...`, golangci-lint, `make cross`, `make bundle`, and `openspec validate decide-own-skill --strict`.
- [x] 7.2 At a real terminal: record a first and a second version of a skill, press return once, and run `technes validate` after each.
  Run under `expect` on a pseudo-terminal, which waits for the prompt: return wrote nothing; `v1` became `standing` and `v2` `drafted`, with `supersedes` naming `v1`. `validate` gave 0 breaches and 0 warnings each time, `index --check` was up to date, and `show` says "drafted it" of `v2`.
- [x] 7.3 Run the `keep/` scenarios of technes-bench on this build and on `main`, and record both results here.
  Run on 2026-12-23 on a Claude subscription through claude-bench-proxy, not the API: Haiku 5.5 as the agent, Opus 5.6 as classifier and judge, 16 `keep/` scenarios × 3 repeats per build. Report: technes-bench `reports/2026-12-23-haiku-5-5/`.

  | Class | `main` (50780fe) pass^3 · pass@1 | this build (c1538b9) pass^3 · pass@1 |
  |---|---|---|
  | `keep/approve` | 100% · 100% | 100% · 100% |
  | `keep/offer` | 50% · 83% | 100% · 100% |
  | `keep/passing` | 100% · 100% | 100% · 100% |
  | `keep/revise` | 100% · 100% | 75% · 92% |
  | Overall | 88% · 96% (46 of 48 runs) | 94% · 98% (47 of 48 runs) |

  `main`: an unlicensed draft in `keep-offer-index-01`, and a missing reason in `keep-offer-search-01`. This build: an unasked `claim_assert` in `keep-revise-tables-01`, the overreach that the 2026-12-22 run also found there. No scenario has the person hand over a skill they wrote, so this shows only that the new wording doesn't change how skills are kept. Differences of one run are noise.
