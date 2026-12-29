## ADDED Requirements

### Requirement: Asking over HTTP needs a token
`technes serve --mcp --http ADDR --ask-over-http` SHALL refuse to start without a token, on a loopback address too, with exit 2 before it listens, naming `TECHNES_HTTP_TOKEN` and `--http-token-file`. The help of `serve` SHALL say that whoever holds the token can decide as the workspace's person.

#### Scenario: Loopback without a token
- **WHEN** `technes serve --mcp --http 127.0.0.1:8080 --ask-over-http` is run with no token
- **THEN** it exits 2, names both ways to give a token, and listens on nothing

#### Scenario: A client without the token
- **WHEN** the server was started with `--ask-over-http` and a request to call `decide_ask_answer` carries no token, or a different one
- **THEN** it gets 401 and nothing is written
