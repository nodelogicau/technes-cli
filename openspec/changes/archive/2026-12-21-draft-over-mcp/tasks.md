## 1. Shared checks

- [x] 1.1 Move `mayAct` and the checks on references out of `internal/cli`, so that the verbs and the tools use the same code. No verb's behaviour or message changes.
- [x] 1.2 If `decide-own-skill` hasn't landed, add its preview to `internal/store`: the next version put together in the system's temporary directory, checked with the validator, giving its digest, `supersedes`, breaches and warnings.

## 2. Who an act is by

- [x] 2.1 Add `--harness` to `serve`, then `TECHNES_HARNESS`, then the client's name, and refuse a write when all are empty. The author is the workspace's person.
- [x] 2.2 Refuse a call that passes `author`, `harness`, `policy` or `standing`, naming it.

## 3. The tools

- [x] 3.1 Add `--read-only`, which leaves the three tools out, and a usage error for it without `--mcp`.
- [x] 3.2 `draft`: check paths, sizes and clashes; `based_on` and `remove`; the temporary directory; `dry_run`; errors that name the caller's paths.
- [x] 3.3 `trial` and `retire`, with `on_request`.
- [x] 3.4 Results equal to the verbs' JSON, with `decide` for `draft` and `trial`, and a note when a list of reasons is empty.
- [x] 3.5 Write the descriptions of design decision 8, and the annotations of decision 10.

## 4. Trials and instructions

- [x] 4.1 Let the `skill` tool load a version on trial by its full name, unless the server is read-only without `--trial`.
- [x] 4.2 List trials in its description by name and harness only, and as now with `--trial`.
- [x] 4.3 Rewrite the instructions' last paragraph, which says that no tool changes a skill. Keep the present text for `--read-only`. Withdrawn reasons stay first.

## 5. Tests

- [x] 5.1 One test for each scenario of the three specs.
- [x] 5.2 For every tool and every argument it takes, over stdio and HTTP: no call writes an act that has no harness, or whose standing is `standing`.
- [x] 5.3 The same files and reasons give the same digest through `technes draft` and the tool.

## 6. Docs and verify

- [x] 6.1 README (the verb table, *In Claude Code*, *Claude Desktop*, *Over HTTP*), `serve`'s help, the package comment in `internal/mcp`, and the Purpose of the `mcp-server` spec, which says that it changes nothing.
- [x] 6.2 The bundle's manifest, and the `technes` skill with its installed copy.
- [x] 6.3 By hand: draft, try and load a skill from Claude Desktop, and record the client name that it and claude.ai send.
  - Done on 2026-12-21 in Claude Desktop: four skills drafted, and `deposit-outcome-on-retire` tried. Desktop sent the client name `local-agent-mode-technes — standing skills, with their reasons`, which names the extension rather than Desktop, and is recorded as the harness of each draft.
  - claude.ai wasn't checked: no hosted server was tried, so whether it sends a client name is still open.
- [x] 6.4 `go vet`, `go test ./...`, golangci-lint, `make cross`, `make bundle`, and `openspec validate draft-over-mcp --strict`.
