## 1. The skill package

- [x] 1.1 Copy `skills/skills.go` and its tests from `episodes-cli` into `skills/`, renamed for technes, with a comment naming the source commit
- [x] 1.2 Write `skills/technes/SKILL.md`: frontmatter, stance, loop, and the sections of design D5, about 8 KB

## 2. The command

- [x] 2.1 Add `technes skill show` with `--harness` and `--json`, needing no workspace
- [x] 2.2 Add `technes skill install` with the presets, `--user`, `--dir`, `--file`, `--force` and `--check`, refusing a foreign file with exit 2
- [x] 2.3 Write help that tells this skill apart from the person's skills
- [x] 2.4 Add `person` to `technes list --json`

## 3. Tests

- [x] 3.1 Port the episodes tests of show, install, markers, check, Cursor, AGENTS.md and the Copilot warning, one for each scenario of `skill-distribution`
- [x] 3.2 Test that each verb and flag the skill names exists, and that its exit codes and environment variables are the tool's
- [x] 3.3 Test that the skill keeps each teaching the spec requires, and names `decide` only as something the person runs
- [x] 3.4 Test `list --json` in an empty workspace

## 4. Repository

- [x] 4.1 Install the skill at `.claude/skills/technes/SKILL.md` with a binary built from the change
- [x] 4.2 Add a CI step that runs `skill install --check`, off Windows as in episodes
- [x] 4.3 README: the `skill` verb, how to install it, and that it isn't served over MCP. Development: the fourth copy of the skill code
- [x] 4.4 In `technes-trial`'s README, say not to install the skill into a cell's project (ask before changing that repository)
- [x] 4.5 Run `go test`, golangci-lint and `make cross`, and read the skill whole as an agent would
