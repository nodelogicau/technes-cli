# technes

A command-line tool for [technes](https://github.com/nodelogicau/technes), a
profile of Agent Skills for procedural memory that keeps its reasons.

It is a sibling of [`particulars`](https://github.com/nodelogicau/particulars-cli),
[`intentions`](https://github.com/nodelogicau/intentions-cli) and
[`episodes`](https://github.com/nodelogicau/episodes-cli), and implements
`technes/0.1`.

A skill says what to do. This tool keeps it with its reasons, tells you when one of
them is withdrawn, and records who decided that this is how things are done.

## Use

```
go install ./cmd/technes
technes init practice --person https://example.com/ada
```

A workspace is for one person, and `--person` can't be changed once there is an
act. The other verbs use the workspace given by `--workspace`, then by
`TECHNES_WORKSPACE`, then the nearest one at or above the current directory.

| Verb | What it does |
|---|---|
| `init [dir] --person <ref>` | Makes a workspace. |
| `draft <dir>` | Copies a skill in as the next version of its name, with its reasons. |
| `trial <name>/v<n>` | Puts a version that this harness drafted on trial. |
| `retire <name>/v<n>` | Sets one aside. Its files and acts are kept. |
| `decide [<name>/v<n>]` | Shows the person a version and asks for their decision. |
| `list [--all]` | Lists skills with their standing. |
| `show <name>[/v<n>] [--history]` | Says what a version rests on and, apart from that, who decided about it. |
| `stale [--all]` | Reports the skills that rest on a withdrawn claim. |
| `index [--check]` | Rebuilds or checks the index. |
| `validate [path]` | Checks a skill or a workspace. See [docs/validator.md](docs/validator.md). |
| `mcp [--trial]` | Serves the standing skills to an MCP client. |
| `version` | Prints the version. |

Every verb but `decide` and `mcp` takes `--json`. No verb runs git: you commit
what was written.

| Exit code | Meaning |
|---|---|
| 0 | Success, also when `stale` finds something. |
| 1 | A runtime error, or `validate` can give no verdict. |
| 2 | A usage error, or a write that was refused. |
| 3 | The skill or version isn't there. |
| 4 | `validate` or `index --check` failed. |
| 5 | There is no workspace. |

### A harness drafts

```
technes draft ./search-web --harness claude-code --author https://example.com/ada \
  --rests-on clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5 \
  --drawn-from https://example.com/runs/42
technes trial search-web/v1 --harness claude-code --author https://example.com/ada
```

The directory is an ordinary skill whose `SKILL.md` declares `technes/0.1`. It is
copied and not changed. An empty list of reasons has to be asked for, with
`--no-claims` or `--no-episodes`.

`draft`, `trial` and `retire` need a harness, because an act without one could be
taken for the person's own. `TECHNES_AUTHOR`, `TECHNES_HARNESS` and
`TECHNES_MODEL` stand in for the flags. A harness can't change the standing of a
version that the person has decided about. For one that somebody else wrote it
needs `--on-request`, which says that the person asked.

A draft can't yet say that it replaces a skill of another name, so renaming and
merging aren't supported. Nor does any verb write an act under a policy. Such acts
are read and shown.

### The person decides

```
technes decide search-web/v1
```

It shows the skill, or what changed since the version you last decided about, with
its reasons. One that was withdrawn comes before anything else. Then you type the
new standing in full. Any other answer writes nothing. Without a version it goes
through those you haven't decided about, and those standing on a withdrawn reason.

**What this doesn't prove.** `decide` needs a terminal and has no option that
answers for you, so a harness is unlikely to decide by a slip. It is no proof of
who typed. A program can fake a terminal or write the file itself, and nothing in
a file can show that an act was really yours. Review the acts in a change as you
would review code.

### A reason is withdrawn

`stale` looks each claim up with the
[`particulars`](https://github.com/nodelogicau/particulars-cli) command. The
claims are in the workspace given by `--claims`, then by `TECHNES_CLAIMS`, then
the one `particulars` finds from the technes workspace.

It says what was withdrawn and why, which skill rests on it, and who approved the
skill. It changes nothing, and what to do is your decision. A claim that can't be
looked up is counted and never called withdrawn, so the tool works without
`particulars`. Up to 0.25.0, `particulars` can say that a claim was withdrawn but
not why or when. That needs a later one, with the `show` verb.

### In Claude Code

```
claude mcp add technes -- technes mcp --workspace /path/to/practice --claims /path/to/claims
```

The server offers the newest `standing` version of each skill through the
[MCP Skills extension](https://github.com/modelcontextprotocol/ext-skills), byte
for byte as it was approved. Its instructions open with any skill that rests on a
withdrawn claim, and ask the model to tell you. The `staleness` and `show` tools
give the same as `technes stale --json` and `technes show --history --json`. No
tool writes anything, so the model can't approve a skill: you run
`technes decide`.

The instructions are written when a session starts, and the tools answer as things
are when they are called. A client that doesn't know the extension still gets the
instructions and the tools.

## Where it came from

The validator was built in the technes repository, from the draft profile and the
Agent Skills specification alone, as the condition for declaring `technes/0.1`.
Its history is kept here. [docs/validator.md](docs/validator.md#what-was-read) says
what its builder read. [SPEC-FEEDBACK.md](SPEC-FEEDBACK.md) lists the 41 questions
it raised, which are settled, and five that the rest of the tool raised, which
aren't.

The technes README decides what the profile requires, not this tool.

## Development

`make test`, `make lint` and `make cross`. The tests use a copy of the declared
README and specs in `internal/validate/testdata/profile`, which came from technes
under CC0.

## License

[MIT](LICENSE).
