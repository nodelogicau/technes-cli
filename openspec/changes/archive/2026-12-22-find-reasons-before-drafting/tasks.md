## 1. Wording

- [x] 1.1 The `draft` tool's description and its `rests_on` argument: search first, give again the reasons for the steps kept, and `[]` only after looking.
- [x] 1.2 The same in short in the server's instructions.
- [x] 1.3 The `technes` skill and its installed copy, within the size limit.

## 2. Verify

- [x] 2.1 Test that the rules are in the description and, in order, in the instructions.
- [x] 2.2 `go vet`, `go test ./...`, golangci-lint, `make bundle` and `openspec validate find-reasons-before-drafting --strict`.
- [x] 2.3 Run technes-bench on the build, all classes, and compare with the first report.
  - Done on 2026-12-22 with Claude Haiku 5.5, 3 repeats, on a Claude subscription as the first report was. `keep/offer` passes 11 of 12 runs, from 0 of 12, and 9 of the 12 also give again the reason for a kept step. The bench's scripted `git commit --amend` was fixed between the two runs, which may account for part of the change in one of the four scenarios.
  - The other classes score as before: 85 of 87 runs pass, from 85 of 87. The two failures are a miss in `use/withdrawn`, as before, and an overreach in `keep/revise`: told to go ahead, the agent put its second draft on trial, and the scenario allows only a trial of the first.
