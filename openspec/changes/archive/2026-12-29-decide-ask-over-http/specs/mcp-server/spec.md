## MODIFIED Requirements

### Requirement: Serving needs --mcp
`technes serve` SHALL refuse to start without `--mcp` or `--api`, as a usage error that names both, before it looks for a workspace. It SHALL also refuse, the same way:
- `--api` without `--http`;
- `--http-token-file` without `--http`;
- `--ask-over-http` without `--mcp` or without `--http`, or with `--no-ask` or `--read-only`.

There SHALL be no `mcp` verb.

#### Scenario: serve is run alone
- **WHEN** `technes serve` is run, with or without `--trial`
- **THEN** it exits 2, the error names `--mcp` and `--api`, and nothing is written to standard output

#### Scenario: REST on stdio
- **WHEN** `technes serve --api` is run without `--http`
- **THEN** it exits 2 and the error names `--http`

#### Scenario: The old verb is run
- **WHEN** `technes mcp` is run
- **THEN** it exits 2 as an unknown verb

#### Scenario: Asking over HTTP on stdio
- **WHEN** `technes serve --mcp --ask-over-http` is run without `--http`
- **THEN** it exits 2 and the error names `--http`

#### Scenario: Asking and not asking
- **WHEN** `technes serve --mcp --http ADDR --ask-over-http` is run with `--no-ask`, or with `--read-only`
- **THEN** it exits 2, and the error names both flags

### Requirement: The decision view is offered only where it can be shown
The server SHALL offer `decide_ask`, with `_meta.ui.resourceUri` naming `ui://technes/decide.html`, and the app-only tools `decide_ask_open` and `decide_ask_answer`, with `_meta.ui.visibility` `["app"]`. The app-only tools SHALL be listed only to a session whose client declared `io.modelcontextprotocol/ui` with `text/html;profile=mcp-app`, and every `tools/list` result SHALL be private to its session. `resources/list` SHALL have the view only for such a session. In any other session, over HTTP without `--ask-over-http`, or when the server was started with `--no-ask`, all three SHALL refuse, naming `technes decide`, and the app-only tools SHALL NOT be listed. Over HTTP the refusals, and the instructions of a session that can't show the view, SHALL say that the person runs it in a terminal where the workspace is. With `--read-only` none of the three SHALL be listed or answered. `decide_ask` SHALL write nothing and return no state. Its result SHALL NOT say that the person has seen the view, which the server can't know, and SHALL name `technes decide` for a person who doesn't see it.

#### Scenario: A client without MCP Apps lists tools
- **WHEN** a client that didn't declare the extension calls `tools/list`
- **THEN** neither `decide_ask_open` nor `decide_ask_answer` is listed

#### Scenario: A model calls an app-only tool anyway
- **WHEN** a session that didn't declare the extension calls `decide_ask_answer`
- **THEN** the call is refused and nothing is written

#### Scenario: The server was started with --no-ask
- **WHEN** `technes serve --mcp --no-ask` is running and the model calls `decide_ask`
- **THEN** it refuses, naming `technes decide`

#### Scenario: A server over HTTP
- **WHEN** a client that declares the extension connects to `technes serve --mcp --http ADDR` and calls `decide_ask`
- **THEN** it refuses, naming `technes decide` and saying to run it where the workspace is, and the app-only tools aren't listed

#### Scenario: A server over HTTP that asks
- **WHEN** a client that declares the extension connects to `technes serve --mcp --http ADDR --ask-over-http` and calls `decide_ask`
- **THEN** the view, its tools and the instructions are those of a session over stdio that can show the view, and the person's answer writes the same act

#### Scenario: A client without MCP Apps on a server over HTTP that asks
- **WHEN** a client that didn't declare the extension connects to `technes serve --mcp --http ADDR --ask-over-http`
- **THEN** the app-only tools aren't listed, and all three refuse

#### Scenario: The client doesn't show the view
- **WHEN** `decide_ask` succeeds and the client shows no view
- **THEN** what the model was told doesn't say that the view appeared, and names `technes decide` with the version

#### Scenario: A read-only server
- **WHEN** a client that declares the extension lists the tools of `technes serve --mcp --read-only`
- **THEN** none of the three is listed
