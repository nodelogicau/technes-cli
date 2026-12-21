## 1. Shared message and check

- [x] 1.1 Move the decision message builder and the act's check from `internal/cli/decide.go` to `internal/practice`, with `decide` calling them unchanged.
- [x] 1.2 Write the message to the rules of design decision 5: withdrawn first with the count, reasons apart from decisions, a harness only as drafter or trial, no recommendation, what each choice does, what wasn't checked.
- [x] 1.3 Test the message against the three cases in `sketches.md`, built from records like the trial's.

## 2. MCP tools

- [x] 2.1 Copy the capability check, signed state and `tools/list` filter from intentions-cli, with origin headers; add `--no-ask`.
- [x] 2.2 Add `decide_ask`, `decide_ask_open` and `decide_ask_answer`, and the `ui://technes/decide.html` resource.
- [x] 2.3 In `decide_ask_answer`, rebuild the message and refuse if its digest differs, as well as the checks `decide` makes.
- [x] 2.4 Name `decide_ask` in the server's instructions and in the refusal for a session without the view.

## 3. The view

- [x] 3.1 Write `decide.html`: the message as text only, the withdrawal and question pinned, the diff folded after 20 lines, a button for each answer with none focused, and **Not now**.
- [x] 3.2 After an answer, send one sentence through `ui/update-model-context`.

## 4. Tests

- [x] 4.1 One test for each scenario of `decisions` and `mcp-server`, over an in-memory MCP session with and without the extension declared.
- [x] 4.2 The view's HTML puts the message in text nodes only.

## 5. Docs

- [x] 5.1 The `technes` skill and its installed copy: ask the person, then call `decide_ask` where it is offered, else ask them to run `technes decide`.
- [x] 5.2 README: deciding in Claude Desktop, and a table of the clients checked.
- [x] 5.3 SPEC-FEEDBACK: whether an act should record the channel it came through.

## 6. Verify

- [x] 6.1 `go vet`, `go test ./...`, golangci-lint, `make cross`, and `openspec validate decide-in-app-view --strict`.
- [x] 6.2 In Claude Desktop, local agent mode: the model can't list or call the app-only tools, the view renders, a click writes the act, and the outcome reaches the model or `show` gives it. Record the result in the README's table.
