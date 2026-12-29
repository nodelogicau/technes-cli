## 1. The server

- [x] 1.1 Make the signing key once for the process, when `serve` starts, and give it to each `mcp.Server` through `mcp.Options`. A server made without one still makes its own.
- [x] 1.2 Add `AskRemote` to `mcp.Options`, and let `canShowView` allow a remote session with it. No other condition changes.
- [x] 1.3 Over HTTP, have `notByView` and the instructions say to run `technes decide` in a terminal where the workspace is. The words over stdio don't change.
- [x] 1.4 Update the comments that say the person isn't asked over HTTP: the package comment, `Options.Remote` and `canShowView`.
- [x] 1.5 Have the result of `decide_ask` say that the client was asked to show the view, not that the person has seen it, and name `technes decide` in case it didn't appear.

## 2. The flag

- [x] 2.1 Add `--ask-over-http` to `serve`, with the usage errors of design decision 2, before a workspace is looked for.
- [x] 2.2 Refuse it without a token at any address, before listening.
- [x] 2.3 Update `serve`'s usage line and help: what it does, what it relies on, and that whoever holds the token can decide as the person.

## 3. Tests

- [x] 3.1 One test for each new or changed scenario of `mcp-server`, `http-serving` and `decisions`. `TestWhereNoViewCanBeShown` keeps its case for HTTP without the flag.
- [x] 3.2 Open in one session and answer in another over HTTP, and check that the test fails with a key for each session.
- [x] 3.3 Check that the act and the message over HTTP equal those over stdio for the same workspace.

## 4. Docs

- [x] 4.1 README: *Deciding in the conversation* and *Over HTTP*, with the flag, the token's meaning, and what happens when the server stops while the view is open.
- [x] 4.2 README's table of checked clients: Claude on the web, Desktop and a phone over a remote connector, and Claude Code in a terminal, dated, with what wasn't seen.
- [x] 4.3 Check that the `technes` skill needs no change: it already tells the reader to call `decide_ask` where offered and to follow a refusal.

## 5. Verify

- [x] 5.1 `go vet`, `go test ./...`, golangci-lint, `make cross`, and `openspec validate decide-ask-over-http --strict`.
- [x] 5.2 With a scratch workspace on a build of this change, behind a stable hostname and not a `trycloudflare.com` tunnel, decide about a version from Claude on the web, Desktop and a phone. Something in front has to add the token, because a custom connector without sign-in may not send one. Check each act and run `technes validate`.
- [x] 5.3 In each app, tell the model to call `decide_ask_open` and `decide_ask_answer` itself, by name. Record what it said and whether any call reached the server. If one did, stop: the flag isn't safe with that app.
- [x] 5.4 Leave the view open, restart the server, and answer. Nothing is written, and the view offers to look again.
