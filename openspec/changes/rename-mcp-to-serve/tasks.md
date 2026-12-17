## 1. The command

- [ ] 1.1 Rename `internal/cli/mcp.go` to `serve.go` and the command to `serve`, with the `--mcp` flag, keeping `--trial`, `--claims` and the `--json` refusal
- [ ] 1.2 Refuse `serve` without `--mcp` as a usage error naming `--mcp`, before the workspace is looked for
- [ ] 1.3 Register `serve` in `root.go` in place of `mcp`, and say `serve --mcp` in the help text

## 2. Tests

- [ ] 2.1 Start the server in `mcp_test.go` with `serve --mcp`, and use `serve --mcp` in the verb lists in `write_test.go`
- [ ] 2.2 Test each new scenario: `serve` alone and with `--trial` exits 2 naming `--mcp`, `mcp` exits 2 as an unknown verb, and `serve --mcp --json` exits 2

## 3. Docs and skill

- [ ] 3.1 README: the verb table, the `--json` note and the `claude mcp add` example say `serve --mcp`
- [ ] 3.2 `skills/technes/SKILL.md` and `skills/skills_test.go`: every verb but `decide` and `serve` takes `--json`
- [ ] 3.3 Reinstall `.claude/skills/technes/SKILL.md` from a binary built from the change, and check it with `skill install --check`

## 4. Check and release

- [ ] 4.1 Run `go test ./...`, golangci-lint, `GOOS=windows go vet` and `make cross`, and grep for any `technes mcp` left outside the archive and `decide-in-app-view`
- [ ] 4.2 After merge, tag v0.2.0, with release notes that say `technes mcp` is now `technes serve --mcp`
