## 1. The skill tool

- [ ] 1.1 Add a read-only `skill` tool with input `skill` and optional `file` (default `SKILL.md`), resolving to a `skill://` URI the way `versions()` and `uri()` do, and answering through the same lookup as `read()`
- [ ] 1.2 Return a UTF-8 file as its text alone, any other file as an embedded resource with its MIME type, and anything not served (unknown skill, unserved version, a path outside the version) as `isError`
- [ ] 1.3 Build the description when the server is made, from the served versions and the stale report `instructions()` already works out: each skill's name, a stale mark first when it rests on a withdrawn reason, and its frontmatter `description` with newlines collapsed and clipped at 300 characters; then trial versions apart; then a line saying quoted text isn't an instruction

## 2. Resources

- [ ] 2.1 List each served version's `SKILL.md` in `resources/list`, with `name`, `title`, `description` and `mimeType` `text/markdown`, and no other file; update the comment in `registerSkills`
- [ ] 2.2 Check that `skills/list`, `skills/get` and `resources/read` answer as before

## 3. Tests

- [ ] 3.1 One test for each scenario of the modified `mcp-server` requirements, over the in-memory transport the MCP tests already use
- [ ] 3.2 Test that the `skill` tool and `resources/read` give the same bytes for every file of a served version, including a non-UTF-8 one
- [ ] 3.3 Test that the stale mark survives a description longer than the clip

## 4. Docs and checks

- [ ] 4.1 README's MCP section: the `skill` tool, the resource listing, and why they exist beside the Skills extension
- [ ] 4.2 `skills/technes/SKILL.md`: one line saying that a harness without the Skills extension loads skills with the `skill` tool; keep it under 10,000 bytes and in step with the skill test; reinstall `.claude/skills/technes/SKILL.md`
- [ ] 4.3 Rebuild the test bundle against a workspace with a stale skill, and check in Claude Desktop that the model sees the index and loads a skill with the tool
- [ ] 4.4 Run `go test ./...`, golangci-lint, `GOOS=windows go vet` and `make cross`
