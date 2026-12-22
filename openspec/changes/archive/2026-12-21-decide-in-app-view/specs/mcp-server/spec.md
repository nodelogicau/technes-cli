## MODIFIED Requirements

### Requirement: No tool writes the person's decision
No tool that the model can call SHALL write an act whose standing is `standing`, that has no `harness`, or that names a `policy`. The act's `source.author` SHALL be the workspace's `person`. Its `source.harness` SHALL be `--harness`, else `TECHNES_HARNESS`, else the name the client gave when it connected, trimmed. When all are empty, a tool that writes SHALL refuse and name `--harness`. The only other write the server makes SHALL be the person's answer in the decision view, through `decide_ask_answer`, which is not offered to the model. A call of `draft`, `trial` or `retire` that passes `author`, `harness`, `policy` or `standing` SHALL be refused, naming it.

#### Scenario: The model is asked to approve a skill
- **WHEN** the person tells the model to make a skill standing, in a session that can show the decision view
- **THEN** the model calls `decide_ask`, which writes nothing, and the person answers in the view

#### Scenario: The model is asked to approve a skill where no view can be shown
- **WHEN** the person tells the model to make a skill standing, in a session that can't show the view
- **THEN** no tool does it, the instructions say that the person runs `technes decide`, and `decide_ask` refuses and says the same

#### Scenario: A client with no name
- **WHEN** a client that gave a blank name calls `draft`, over stdio or HTTP, and no harness is set
- **THEN** it is refused, the message names `--harness`, and nothing is written

#### Scenario: The model names a harness
- **WHEN** a client calls `draft` with `harness` set to an empty string
- **THEN** it is refused, naming `harness`, and nothing is written

## ADDED Requirements

### Requirement: The decision view is offered only where it can be shown
The server SHALL offer `decide_ask`, with `_meta.ui.resourceUri` naming `ui://technes/decide.html`, and the app-only tools `decide_ask_open` and `decide_ask_answer`, with `_meta.ui.visibility` `["app"]`. The app-only tools SHALL be listed only to a session whose client declared `io.modelcontextprotocol/ui` with `text/html;profile=mcp-app`, and every `tools/list` result SHALL be private to its session. `resources/list` SHALL have the view only for such a session. In any other session, over HTTP, or when the server was started with `--no-ask`, all three SHALL refuse, naming `technes decide`, and the app-only tools SHALL NOT be listed. With `--read-only` none of the three SHALL be listed or answered. `decide_ask` SHALL write nothing and return no state.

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
- **THEN** it refuses, naming `technes decide`, and the app-only tools aren't listed

#### Scenario: A read-only server
- **WHEN** a client that declares the extension lists the tools of `technes serve --mcp --read-only`
- **THEN** none of the three is listed

### Requirement: The model learns the outcome without producing it
After the person answers, the view SHALL tell the model the outcome in one sentence through `ui/update-model-context`, and SHALL NOT post a message as the person. In a session that can show the view, the server's instructions SHALL say to call `decide_ask` only when the person asks to decide, and to read the outcome with `show` when it isn't told.

#### Scenario: The person makes a version standing
- **WHEN** the person presses **Make v2 standing** in the view
- **THEN** the model's context gains "The person made search-web/v2 standing", and `show` agrees
