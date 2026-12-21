## 1. Instructions

- [ ] 1.1 Rebase on `main` once `draft-over-mcp` (PR #13) is merged
- [ ] 1.2 In `internal/mcp/server.go`, pass the served skills from `opening` to `instructions`, and write the list after the withdrawn reasons and before everything else
- [ ] 1.3 Give each standing skill's description clipped to 150 characters, with the stale mark before it, and the ask to load a skill that fits with `skill`
- [ ] 1.4 Keep the described part of the list within 2,000 characters, name the rest on one line, and point to the `skill` tool's description
- [ ] 1.5 Leave versions on trial out of the list, and say when no skill is standing

## 2. Tests

- [ ] 2.1 Test that the instructions name every standing skill with its description, after the withdrawn reasons and before the notes on `staleness` and `show`
- [ ] 2.2 Test the stale mark, the 150-character clip and the 2,000-character limit with forty skills, every name present
- [ ] 2.3 Test that a version on trial is left out, with and without `--trial`, and the wording with nothing standing
- [ ] 2.4 Run `go test ./...`, `go vet ./...`, golangci-lint and `make bundle`

## 3. Docs and checking by hand

- [ ] 3.1 Update `README.md` where it says what the instructions hold, and say what to add to a client's preferences when it passes on neither the instructions nor the tools' descriptions
- [ ] 3.2 Run `openspec validate name-skills-in-instructions --strict`
- [ ] 3.3 By hand: install the bundle in Claude Desktop, start a chat about something a skill covers without naming it, and record whether the model sees the list and loads the skill
