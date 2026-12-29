## 1. The server

- [ ] 1.1 Make the signing key once for the process, when `serve` starts, and give it to each `mcp.Server` through `mcp.Options`. A server made without one still makes its own.
- [ ] 1.2 Add `AskRemote` to `mcp.Options`, and let `canShowView` allow a remote session with it. No other condition changes.
- [ ] 1.3 Over HTTP, have `notByView` and the instructions say to run `technes decide` in a terminal where the workspace is. The words over stdio don't change.
- [ ] 1.4 Update the comments that say the person isn't asked over HTTP: the package comment, `Options.Remote` and `canShowView`.

## 2. The flag

- [ ] 2.1 Add `--ask-over-http` to `serve`, with the usage errors of design decision 2, before a workspace is looked for.
- [ ] 2.2 Refuse it without a token at any address, before listening.
- [ ] 2.3 Update `serve`'s usage line and help: what it does, what it relies on, and that whoever holds the token can decide as the person.

## 3. Tests

- [ ] 3.1 One test for each new or changed scenario of `mcp-server`, `http-serving` and `decisions`. `TestWhereNoViewCanBeShown` keeps its case for HTTP without the flag.
- [ ] 3.2 Open in one session and answer in another over HTTP, and check that the test fails with a key for each session.
- [ ] 3.3 Check that the act and the message over HTTP equal those over stdio for the same workspace.

## 4. Docs

- [ ] 4.1 README: *Deciding in the conversation* and *Over HTTP*, with the flag, the token's meaning, and what happens when the server stops while the view is open.
- [ ] 4.2 README's table of checked clients: Claude on the web, Desktop and a phone over a remote connector, and Claude Code in a terminal, dated, with what wasn't seen.
- [ ] 4.3 Check that the `technes` skill needs no change: it already tells the reader to call `decide_ask` where offered and to follow a refusal.

## 5. Verify

- [ ] 5.1 `go vet`, `go test ./...`, golangci-lint, `make cross`, and `openspec validate decide-ask-over-http --strict`.
- [ ] 5.2 With a scratch workspace on a build of this change, behind a stable hostname and not a `trycloudflare.com` tunnel, decide about a version from Claude on the web, Desktop and a phone. Something in front has to add the token, because a custom connector without sign-in may not send one. Check each act and run `technes validate`.
- [ ] 5.3 In each app, tell the model to call `decide_ask_open` and `decide_ask_answer` itself, by name. Record what it said and whether any call reached the server. If one did, stop: the flag isn't safe with that app.
- [ ] 5.4 Leave the view open, restart the server, and answer. Nothing is written, and the view offers to look again.
