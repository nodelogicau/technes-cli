## MODIFIED Requirements

### Requirement: The tools read and don't write
The server SHALL offer a `staleness` tool and a `show` tool, whose results equal the JSON of `technes stale` and `technes show --history`, worked out at each call. No tool that the model can call SHALL write a version or an act. The only write the server makes SHALL be the person's answer in the decision view, through `decide_ask_answer`.

#### Scenario: A claim is retracted during a session
- **WHEN** a claim is retracted after the client connected, and the model calls `staleness`
- **THEN** the result includes the skill that rests on it

#### Scenario: The model is asked to approve a skill
- **WHEN** the person tells the model to make a skill standing, in a session that can show the decision view
- **THEN** the model calls `decide_ask`, which writes nothing, and the person answers in the view

#### Scenario: The model is asked to approve a skill where no view can be shown
- **WHEN** the person tells the model to make a skill standing, in a session that can't show the view
- **THEN** `decide_ask` refuses, and its refusal says that the person runs `technes decide`

## ADDED Requirements

### Requirement: The decision view is offered only where it can be shown
The server SHALL offer `decide_ask`, with `_meta.ui.resourceUri` naming `ui://technes/decide.html`, and the app-only tools `decide_ask_open` and `decide_ask_answer`, with `_meta.ui.visibility` `["app"]`. The app-only tools SHALL be listed only to a session whose client declared `io.modelcontextprotocol/ui` with `text/html;profile=mcp-app`, and every `tools/list` result SHALL be private to its session. In any other session, or when the server was started with `--no-ask`, all three SHALL refuse, naming `technes decide`. `decide_ask` SHALL write nothing and return no state.

#### Scenario: A client without MCP Apps lists tools
- **WHEN** a client that didn't declare the extension calls `tools/list`
- **THEN** neither `decide_ask_open` nor `decide_ask_answer` is listed

#### Scenario: A model calls an app-only tool anyway
- **WHEN** a session that didn't declare the extension calls `decide_ask_answer`
- **THEN** the call is refused and nothing is written

#### Scenario: The server was started with --no-ask
- **WHEN** `technes serve --mcp --no-ask` is running and the model calls `decide_ask`
- **THEN** it refuses, naming `technes decide`

### Requirement: The model learns the outcome without producing it
After the person answers, the view SHALL tell the model the outcome in one sentence through `ui/update-model-context`, and SHALL NOT post a message as the person. The server's instructions SHALL say to call `decide_ask` only when the person asks to decide, and to read the outcome with `show` when it isn't told.

#### Scenario: The person makes a version standing
- **WHEN** the person presses **Make v2 standing** in the view
- **THEN** the model's context gains "The person made search-web/v2 standing", and `show` agrees
