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
- `env` SHALL set `TECHNES_CLAIMS` to `${user_config.claims_url}`, and nothing else;
- `compatibility.platforms` SHALL list `darwin` and `win32`;
- `tools` SHALL list `skill`, `staleness` and `show`, and no other tool.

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

### Requirement: User configuration
The manifest SHALL declare three settings, none of which is a token:
- `user_config.workspace`: type `directory`, required, described as the folder containing `technes.yaml` or a `.technes` pointer;
- `user_config.claims`: type `directory`, optional, default empty, described as the `particulars` workspace that holds the claims;
- `user_config.claims_url`: type `string`, optional, default empty, described as the URL of a hosted `particulars` that holds the claims, to be signed in to with `technes claims login`.

When both `claims` and `claims_url` are given, `claims` SHALL be used.

A blank `claims` SHALL be treated as unset, whether it reaches `technes serve` as an empty `--claims` or as the unfilled placeholder `${user_config.claims}`: claims are then looked up as `technes serve --mcp` looks them up without `--claims`. A blank `claims_url` SHALL likewise be treated as unset, whether `TECHNES_CLAIMS` is empty or the unfilled placeholder `${user_config.claims_url}`.

#### Scenario: A folder that isn't a workspace
- **WHEN** the person picks a folder with no `technes.yaml` and no `.technes` pointer
- **THEN** the server exits with code 5, and the message on stderr names the folder

#### Scenario: No claims folder
- **WHEN** the claims setting is left blank
- **THEN** the server starts, and claims are looked up through `particulars` from the technes workspace, as they are with no `--claims`

#### Scenario: An unfilled placeholder
- **WHEN** `technes serve --mcp` is given `--claims` with the literal value `${user_config.claims}`
- **THEN** claims are looked up exactly as they are with no `--claims`, including through `TECHNES_CLAIMS` when it is set

#### Scenario: A hosted store
- **WHEN** the claims folder is blank, the claims URL is `https://host/particulars`, and the person has signed in to it
- **THEN** the `skill` tool's description marks a skill whose reason was withdrawn in the hosted store

#### Scenario: Both claims settings are blank
- **WHEN** `technes serve --mcp` is given both unfilled placeholders
- **THEN** it starts, and claims are looked up as they are with neither `--claims` nor `TECHNES_CLAIMS`

### Requirement: Documented Desktop install
The README SHALL have a "Claude Desktop" section. It SHALL say:
- how to install the bundle from a release;
- what each setting is for;
- how to sign in to a hosted `particulars` with `technes claims login`, and how long that lasts;
- that the model reaches skills through the `skill` tool;
- that withdrawn reasons need the `particulars` command on the PATH Desktop gives the server, unless the claims are at a URL;
- how to build a bundle with `make bundle`.

#### Scenario: Following the README
- **WHEN** a person opens `technes-<version>.mcpb` with Claude Desktop and picks their workspace as the README says
- **THEN** the model lists their standing skills from the `skill` tool's description, and can load one
