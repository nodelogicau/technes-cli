## 1. Bundle

- [x] 1.1 Port `scripts/build-bundle.sh` from episodes-cli @45b4a06 with an origin comment: binary `technes`, output `technes-<version>.mcpb`, and a sanity check that also asserts the `claims` setting is an optional `directory`
- [x] 1.2 Write `bundle/manifest.json.tmpl`: name, display name, description and long description; `serve --mcp --workspace ${user_config.workspace} --claims ${user_config.claims}` with darwin and win32 overrides; the `skill`, `staleness` and `show` tools; the two settings; `darwin` and `win32`
- [x] 1.3 Make `bundle/icon.png`, a 64×64 RGBA PNG distinct from the other three bundles' icons

## 2. Build and release

- [x] 2.1 `.goreleaser.yaml`: add `universal_binaries` with the bundle post hook, and `dist/*.mcpb` in `checksum.extra_files` and `release.extra_files`; update the origin comment
- [x] 2.2 `Makefile`: add `bundle: cross`
- [x] 2.3 `.github/workflows/ci.yml`: add a macOS `bundle` job that runs `make bundle`, unzips the result, and checks that the darwin binary is universal, both binaries are present, and the manifest parses
- [x] 2.4 Run `goreleaser release --snapshot --clean` and check that the bundle is in `dist/` and listed in `checksums.txt`

## 3. Checks

- [x] 3.1 Check that `technes serve --mcp --workspace <dir> --claims ""` starts and looks claims up as without `--claims`, and that a folder that isn't a workspace exits 5 naming it
- [x] 3.2 Check that a non-universal darwin binary makes `scripts/build-bundle.sh` fail without writing a bundle
- [x] 3.3 Install the locally built bundle in Claude Desktop with the trial workspace and the claims folder left blank, and with it given; check that the model sees the index, the stale mark, and loads a skill
- [x] 3.4 Run `go test ./...`, golangci-lint, `GOOS=windows go vet` and `make cross`
- [x] 3.5 `technes serve`: treat `--claims` of exactly `${user_config.claims}` as not given, with a test tied to the manifest

## 4. Docs

- [x] 4.1 README: a "Claude Desktop" section (install from a release, the two settings, the `skill` tool, `particulars` on PATH, `make bundle`), and the bundle in the install section's list of release assets if there is one
