## MODIFIED Requirements

### Requirement: Desktop extension bundle
Each release SHALL attach `technes-<version>.mcpb`. It SHALL be a zip that contains:
- `manifest.json`, with `manifest_version` `0.3`, `name` `technes`, and `version` equal to the release;
- an icon;
- the server binaries under `server/`, for darwin (universal) and win32 (x64).

The manifest SHALL describe the server as follows:
- `server.type` SHALL be `binary`;
- `mcp_config.command` SHALL point at the bundled binary through `${__dirname}`, with `platform_overrides`;
- `args` SHALL be `serve --mcp --workspace ${user_config.workspace} --claims ${user_config.claims}`;
- `compatibility.platforms` SHALL list `darwin` and `win32`;
- `tools` SHALL list `skill`, `staleness`, `show`, `draft`, `trial`, `retire` and `decide_ask`, and no other tool;
- its descriptions SHALL say that the model can draft and try a skill, and that only the person approves one, through the `technes` CLI or in the view that `decide_ask` shows.

A bundle whose macOS binary isn't universal SHALL NOT be produced.

#### Scenario: Bundle contents
- **WHEN** `make bundle` runs after a cross-compile
- **THEN** the `.mcpb` contains `manifest.json` with the build's version and every binary the manifest references, and the manifest parses as JSON

#### Scenario: Release asset
- **WHEN** a tag is released
- **THEN** the release includes `technes-<version>.mcpb` alongside the archives, and `checksums.txt` lists it

#### Scenario: A single-architecture macOS binary
- **WHEN** the bundle script is given a darwin binary that isn't universal
- **THEN** it exits non-zero and writes no bundle

#### Scenario: The manifest and the server agree
- **WHEN** the server is started with the manifest's `args` and a client that doesn't declare MCP Apps lists its tools
- **THEN** they are the tools that the manifest lists
