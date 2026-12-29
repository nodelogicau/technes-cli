# technes

A command-line tool for [technes](https://github.com/nodelogicau/technes), a
profile of Agent Skills for procedural memory that keeps its reasons.

It is a sibling of [`particulars`](https://github.com/nodelogicau/particulars-cli),
[`intentions`](https://github.com/nodelogicau/intentions-cli) and
[`episodes`](https://github.com/nodelogicau/episodes-cli), and implements
`technes/0.1`.

A skill says what to do. This tool keeps it with its reasons, tells you when one of
them is withdrawn, and records who decided that this is how things are done.

## Install

On macOS or Linux, from the same tap as `particulars`, `intentions` and
`episodes`:

```sh
brew install nodelogicau/tap/technes
```

On Linux or macOS without Homebrew, including CI runners, containers and agent
sandboxes:

```sh
curl -sSL https://raw.githubusercontent.com/nodelogicau/technes-cli/main/install.sh | sh
```

The script downloads the release archive for your platform (amd64 or arm64),
checks it against the release's `checksums.txt`, and never prompts. It installs
to `/usr/local/bin` when it can, directly or through passwordless `sudo`,
otherwise to `~/.local/bin`, and says where. It needs `curl` or `wget`, and
`sha256sum` or `shasum`, so it also runs on Alpine's BusyBox. Set
`TECHNES_VERSION=v0.1.0` to pin a release, or `TECHNES_INSTALL_DIR=…` to choose
the directory. In a Dockerfile:

```dockerfile
RUN wget -qO- https://raw.githubusercontent.com/nodelogicau/technes-cli/main/install.sh \
      | TECHNES_VERSION=v0.1.0 TECHNES_INSTALL_DIR=/usr/local/bin sh
```

Each [release](https://github.com/nodelogicau/technes-cli/releases) also has an
archive for darwin, linux and windows on amd64 and arm64, a Claude Desktop
extension, `technes-<version>.mcpb` (see [Claude Desktop](#claude-desktop)), and
a `checksums.txt` of their SHA-256 sums. The binaries are not signed or
notarised: if macOS refuses to run one, clear its quarantine flag with
`xattr -d com.apple.quarantine technes`. From source, `go install ./cmd/technes`.

## Use

```
technes init practice --person https://example.com/ada
```

A workspace is for one person, and `--person` can't be changed once there is an
act. The other verbs use the workspace given by `--workspace`, then by
`TECHNES_WORKSPACE`, then the nearest one at or above the current directory.
`technes workspace` says which one that is, how it was found, and where its
claims are looked up.

A workspace kept in a repository's subdirectory, or elsewhere, can be found from
the repository with a `.technes` pointer, as `particulars`, `intentions` and
`episodes` do:

```
technes init practice --person https://example.com/ada --pointer   # makes ./.technes
technes workspace pointer practice                                  # for one that exists
```

A pointer's first line that isn't blank or a `#` comment is the workspace's
path, relative to the pointer's directory or absolute. In each directory a
workspace's `technes.yaml` comes before a pointer, and a pointer is followed one
hop. The path is written relative when the workspace is at or below the pointer,
so it can be committed, and absolute otherwise, when it works only on that
machine. A pointer isn't written inside a workspace, where it could change a skill
version's digest, and one naming another workspace is replaced only with
`--force`.

| Verb | What it does |
|---|---|
| `init [dir] --person <ref> [--pointer]` | Makes a workspace, and with `--pointer` a `.technes` here naming it. |
| `draft <dir>` | Copies a skill in as the next version of its name, with its reasons. |
| `trial <name>/v<n>` | Puts a version that this harness drafted on trial. |
| `retire <name>/v<n>` | Sets one aside. Its files and acts are kept. |
| `decide [<name>/v<n> \| <dir>]` | Shows the person a version, or a skill they wrote, and asks for their decision. |
| `list [--all]` | Lists skills with their standing. |
| `show <name>[/v<n>] [--history]` | Says what a version rests on and, apart from that, who decided about it. |
| `stale [--all]` | Reports the skills that rest on a withdrawn claim. |
| `index [--check]` | Rebuilds or checks the index. |
| `validate [path]` | Checks a skill or a workspace. See [docs/validator.md](docs/validator.md). |
| `serve --mcp [--read-only] [--no-ask] [--harness H] [--trial] [--api] [--http ADDR [--ask-over-http]]` | Serves the standing skills to an MCP client, over stdio or HTTP, with tools to draft and try one, and read-only views over HTTP. |
| `workspace` | Says which workspace is used, how it was found, and where its claims are. |
| `workspace pointer [dir] [--at D] [--force]` | Writes a `.technes` pointer to a workspace. |
| `skill show\|install` | Shows or installs the skill that teaches an agent to use technes. |
| `version` | Prints the version. |

Every verb but `decide` and `serve` takes `--json`. `init` and `skill` need no
workspace. No verb runs git: you commit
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
its reasons. One that was withdrawn comes before anything else, with how many of the
reasons still stand. Who recorded a reason is kept apart from who decided, and each
answer says what it does. Nothing is recommended. Then you type the new standing in
full. Any other answer writes nothing. Without a version it goes
through those you haven't decided about, and those standing on a withdrawn reason.

**What this doesn't prove.** `decide` needs a terminal and has no option that
answers for you, so a harness is unlikely to decide by a slip. It is no proof of
who typed. A program can fake a terminal or write the file itself, and nothing in
a file can show that an act was really yours. Review the acts in a change as you
would review code.

**A skill you wrote.** To record a procedure of your own, such as a certificate
renewal that comes round once a year, give `decide` its directory as a path, with
its reasons given or declined as for `draft`:

```
technes decide ./renew-cert --no-claims --no-episodes
```

It shows the skill as the next version of its name, with what changed since the
version you last decided about, and asks for its standing: `standing`, `trial` or
`drafted`. The answer writes the version and one act by you, with no harness, so
you are recorded as having written it. Nothing is put in the workspace before you
answer, and if the files change while you read, nothing is written. A path is
written with `./`, `../` or from the root, so that `search-web/v1` is always a
version.

Every answer is a decision, `drafted` included. No harness can then put that
version on trial or retire it, though one can still draft the next version. A
version you left `drafted` isn't asked about again: run `technes decide
renew-cert/v1` when you want to decide. A skill that a harness wrote is for the
harness to draft, since a version's first act says who wrote it.

In Claude Desktop you can also decide in the conversation: see
[Deciding in the conversation](#deciding-in-the-conversation). The view takes
versions only, not a directory.

### A reason is withdrawn

`stale` looks each claim up with the
[`particulars`](https://github.com/nodelogicau/particulars-cli) command. The
claims are in the workspace given by `--claims`, then by `TECHNES_CLAIMS`, then
the one `particulars` finds from the technes workspace. That is found from the
workspace, not from where you run technes, so a `.dkf` beside a `.technes` isn't
the one used unless the workspace finds it too. `technes workspace` shows which.

`--claims` and `TECHNES_CLAIMS` can also be the URL of a `particulars` server
with its REST views on (`particulars serve --api --http …`). Each claim is then
looked up with `GET <url>/api/v1/objects/{id}`, which has the same value as
`particulars show`, and no command is run. Two rules apply:
- **The token** is `$TECHNES_CLAIMS_TOKEN`, sent as `Authorization: Bearer`.
  It's never taken from a flag value and never shown: `technes workspace` says
  only whether one is set.
- **Plain `http://` is only for loopback,** so a token is never sent in the
  clear. Any other `http://` URL is a usage error. Redirects aren't followed.

A 404 means the server has no such claim. If the token is refused, or the server
gives no answer, every reason in that report is counted as unchecked, as for a
missing `particulars`.

It says what was withdrawn and why, which skill rests on it, and who approved the
skill. It changes nothing, and what to do is your decision. A claim that can't be
looked up is counted and never called withdrawn, so the tool works without
`particulars`. Up to 0.25.0, `particulars` can say that a claim was withdrawn but
not why or when. That needs a later one, with the `show` verb.

### In Claude Code

```
claude mcp add technes -- technes serve --mcp --workspace /path/to/practice --claims /path/to/claims
```

Up to v0.1.1 this was `technes mcp`. Since v0.2.0 it is `technes serve --mcp`, as
in `particulars`, `intentions` and `episodes`, and `technes mcp` is an unknown verb.

The server offers the newest `standing` version of each skill through the
[MCP Skills extension](https://github.com/modelcontextprotocol/ext-skills), byte
for byte as it was approved. Its instructions open with any skill that rests on a
withdrawn claim, and ask the model to tell you. What follows depends on the client:
- **One that declares the extension** (`io.modelcontextprotocol/skills`) lists the
  skills itself, so the instructions and the `skill` tool's description only say so.
  It has to declare it as it asks for them: an interactive Claude Code 2.1.353
  session lists the skills through the extension, but declares it only then, so it
  gets the list below too. `claude -p` doesn't use the extension.
- **Any other** gets a list in the instructions: the standing skills, stale ones
  first, each with its description clipped to 150 characters, and a request to load
  one that fits before acting. The list is at most 2,000 characters. Past that it
  says how many more there are, and to find them with the `skill` tool's `query`.
  Versions on trial aren't in it.

The `staleness` and `show` tools
give the same as `technes stale --json` and `technes show --history --json`.

**Tools that write.** `draft`, `trial` and `retire` do what the verbs of those names
do, with the same checks, for a harness that has no shell. No tool that the model can
call makes a version `standing` or changes what you decided, so the model can't
approve a skill: you run `technes decide`, or answer in
[the view](#deciding-in-the-conversation). Up to v0.4.0 the server only read.
`--read-only` leaves the three and `decide_ask` out, and a version on trial then can't be loaded unless you give `--trial`.

- **`draft`** takes the skill's `files` as text, with `rests_on` and `drawn_from`,
  where `[]` says that there is no reason. `based_on` starts from an earlier version
  of the same skill, so that only the files that change are sent, and `remove` leaves
  some out. Reasons aren't carried over. `dry_run` gives the version's name and
  digest and what the validator says, and writes nothing. A draft may have 100 files
  and 1 MiB in all.
- **`trial` and `retire`** take a `version`, and `on_request` as the verbs take
  `--on-request`.
- **Who it is by.** The author is the workspace's person. The harness is `--harness`,
  else `TECHNES_HARNESS`, else the name that the client gives when it connects. With
  none, these tools refuse. A call can't set either. `--harness` is for a server with
  one client: on a shared one it makes every client the same harness, so each could
  try and retire the others' drafts. A client's name is what it says it is, not proof.
- **Trials.** The `skill` tool loads a version on trial by its full name, such as
  `search-web/v2`. Its description lists trials apart, by name and the harness that
  drafted them, and leaves out their own text, which nobody has approved. The Skills
  extension serves them only with `--trial`.

Not every client uses the extension, or passes the instructions on to the model.
In a test, Claude Desktop's chat and agent mode did neither, but every client
passed on the tools and their descriptions. Some clients show the model only a
tool's name until it loads the tool. So the server also offers:
- **A `skill` tool**, which gives a served skill's `SKILL.md`, or another of its
  files as `file`, byte for byte as `resources/read` gives it. Its description
  lists the skills served, each with the description from its frontmatter, in at
  most 2,000 characters. A skill that rests on a withdrawn reason comes first and is
  marked there, before its own description, and pointed to `staleness`. A skill,
  version or file that isn't served when the tool is called is refused.
  With `query` in place of `skill`, it finds up to 10 served skills by the words of
  their names and descriptions. A word in the name counts for more, "plan" finds
  "planning", and words of fewer than three letters are ignored. It compares words,
  not meanings.
- **The `SKILL.md` of each served skill in `resources/list`**, for a client that
  offers resources to attach. The other files are read by URI, as the extension
  does.

The instructions and the `skill` tool's index are worked out when a session
starts, from the same report. The tools answer as things are when they are
called.

### Deciding in the conversation

In a client that shows [MCP Apps](https://github.com/modelcontextprotocol/ext-apps)
views, ask the model to approve, keep or retire a skill. It calls `decide_ask` with
the version, which writes nothing and shows you a view with the same message as
`technes decide`:
- what was withdrawn and the question come first, and a change of more than 20 lines
  is folded;
- there is a button for each standing and **Not now**, which writes nothing, and
  each says what it does.

Your click writes the same act as typing the standing in a terminal: yours, with no
harness. The view's buttons call two tools, `decide_ask_open` and
`decide_ask_answer`, that the client keeps from the model. The server lists them only
to a client that declares MCP Apps. It writes nothing if the files, the standing, the
person or anything else in the message changed while the view was open: it then
offers to look again. Afterwards the view tells the model what you chose.

This works over stdio, and over HTTP
[if you turn it on](#asking-over-http). In any other client, and with
`serve --mcp --no-ask`, `decide_ask` refuses and names `technes decide`. It relies on
the client keeping the view's tools from its model. One that declares MCP Apps and
doesn't do that would let the model decide, so use `--no-ask` there, or leave out
`--ask-over-http`.

Clients checked:

| Client | What happens |
|---|---|
| Claude Desktop 19.39161.7, December 2026 | The view is shown, over a second connection that Desktop opens for it, and a click writes the person's act, with no harness. The model doesn't see the view's tools, and it knows the answer afterwards. With `intentions`, whose view works the same way, Desktop also refused a model's call to such a tool. |
| Claude on the web, Claude Desktop 20.3155.2 and Claude on a phone, over a remote connector, 29 December 2026 | With `--ask-over-http`, the view is shown and a click writes the person's act, with no harness. The model doesn't see the view's tools. Told to call them by name, it got "No such tool available" from the client in each, and no call reached the server. On Desktop, which was running when the connector was added, the view didn't appear until Desktop was restarted. |
| Claude Code in a terminal, over the same connector, 29 December 2026 | It doesn't declare MCP Apps, so `decide_ask` refuses and the view's tools aren't listed. |

### Claude Desktop

Each release also has `technes-<version>.mcpb`, a Claude Desktop extension that
bundles the server for macOS (a universal binary) and Windows (x64). Open the
file with Claude Desktop, and it asks for two settings:
- **technes workspace**, required: the folder containing `technes.yaml`, or a
  `.technes` pointer to one. A folder that is neither stops the server, exit 5.
- **Claims workspace**, optional: the `particulars` workspace that holds the
  claims your skills rest on. Left blank, `particulars` finds it from the
  technes workspace, as `serve --mcp` does without `--claims`.

The extension runs `technes serve --mcp` with those settings and lists its seven
tools, `skill`, `staleness`, `show`, `draft`, `trial`, `retire` and `decide_ask`. Desktop's clients don't use the Skills
extension or the server's instructions, so the model reaches your skills through
the `skill` tool: its description lists them and marks any that rest on a
withdrawn reason. The model can draft a skill and put it on trial, by the name that
Desktop gives itself, which in December 2026 was `local-agent-mode-` followed by the
extension's name. You approve one with `technes decide` in a terminal, or
[in the conversation](#deciding-in-the-conversation). There is no `--trial`,
`--read-only` or `--no-ask` setting.

Where Desktop shows the model only the tools' names until it loads one, nothing
tells it which skills you have, and it uses one only when you ask. Add a line to
your preferences in Claude's settings, such as: "At the start of a task, load the
technes `skill` tool and follow any of my standing skills that fit." It names no
skill, so it needn't change when your skills do.

Withdrawn reasons are looked up with the `particulars` command, which must be on
the PATH Desktop gives the server. On macOS Desktop passes your login shell's
PATH. Where `particulars` isn't found, every reason is counted as unchecked and
none as withdrawn, and the skills are still served. Build a bundle locally with
`make bundle`.

### Over HTTP

```
TECHNES_HTTP_TOKEN=… technes serve --mcp --api --http :8080 --workspace /data/practice
```

`--http ADDR` serves MCP Streamable HTTP at `/mcp` instead of over stdio, as the
other memory CLIs do, so a hosted deployment can start each of them the same way.

- **Token.** Every request to `/mcp` and `/api/` needs
  `Authorization: Bearer <token>`. The token is the trimmed contents of
  `--http-token-file`, else `$TECHNES_HTTP_TOKEN`. It's never taken from a flag
  value.
- **No token.** Without one, the server listens only on loopback (`127.0.0.1`,
  `::1` or `localhost`) and refuses any other address. `/api/` then answers only
  requests addressed to loopback, which stops DNS rebinding.
- **Writing.** The `draft`, `trial` and `retire` tools are on unless
  `--read-only` is given. Give `--harness` only when every client is the same one.
  `decide_ask` refuses unless `--ask-over-http` is given: you decide with
  `technes decide`, in a terminal where the workspace is.
- **Readiness.** `GET /healthz` answers `{"status":"ok","version":…}` without
  the token. Every other path is 404.
- **Sessions.** Each session's instructions are worked out when it starts, so a
  server that has run for days still opens with what is stale now.
- **Shutdown.** On SIGTERM or SIGINT the server stops accepting connections,
  lets calls in flight finish for up to 30 seconds, and exits 0.
- **TLS** is left to a proxy in front.

#### Asking over HTTP

```
TECHNES_HTTP_TOKEN=… technes serve --mcp --http :8080 --ask-over-http --workspace /data/practice
```

With `--ask-over-http`, [`decide_ask`](#deciding-in-the-conversation) shows its view
over HTTP too, to a client that declares MCP Apps. It is for a workspace on a server,
where you may have only Claude on the web or a phone.

- **The token stands for you.** Whoever holds it can decide as the workspace's
  person, with a script as well as with the view. Use this only for a server that you
  alone use, and don't let a proxy add the token for anybody else. It is needed on
  loopback too: without one the server doesn't start.
- **The client keeps the tools from its model**, as over stdio. The table above says
  which clients were checked, and what wasn't seen.
- **If the server stops while the view is open**, your answer is refused and nothing
  is written. The view offers to look again. The same happens if the answer reaches
  another instance of the server.
- It can't be given with `--no-ask` or `--read-only`.

#### Read-only views

`--api` (which needs `--http`) adds read-only views under `/api/v1/` on the same
listener, for an app that needs no model. Each body has the value of a verb's
`--json` output:

| Route | Query | Same value as |
|---|---|---|
| `/api/v1/skills` | `all` | `list [--all] --json` |
| `/api/v1/skills/{name}` | — | `show <name> --history --json` |
| `/api/v1/skills/{name}/v{n}` | — | `show <name>/v<n> --history --json` |
| `/api/v1/stale` | `all` | `stale [--all] --json` |
| `/api/v1/validate` | — | `validate --json` (a workspace with errors is still 200, with the findings) |
| `/api/v1/status` | — | `workspace --json` |
| `/api/v1/openapi.json` | — | the OpenAPI 3.1 document |

The conventions are those of the other memory CLIs:
- GET and HEAD only, otherwise 405;
- an unknown, repeated or malformed parameter is a 400 `usage` error that names
  it;
- errors are `{"error":{"code","message"}}`, with the CLI's codes;
- every response has an `ETag`, and `If-None-Match` gets 304.

`--api` works with or without `--mcp`.

A hosted technes has no `particulars` workspace on its disk. It reaches the
person's claims through their `particulars` server instead, for example:

```
TECHNES_CLAIMS=https://memory.example/particulars \
TECHNES_CLAIMS_TOKEN=… technes serve --mcp --api --http :8080 --workspace /data/practice
```

The deployment issues that token, one that can read only that person's
`particulars` views.

### Teaching an agent

```
technes skill install            # .claude/skills/technes/SKILL.md in this project
technes skill install --user     # for every project
```

The `technes` skill is the tool's own, not one of yours. It teaches an agent to
offer a skill before drafting it, to give reasons it can point to, to ask you to
run `technes decide` or show you the view, and never to decide for you, and to tell you first when a reason was
withdrawn. Without `particulars` it cites the URL of wherever a rule is stated,
and tells you that `stale` can't check it.

`--harness` writes it for `copilot`, `agents`, `cursor` or `agents-md` instead,
and `skill install --check` exits 4 when an installed copy is out of date. The
skill ships in the binary, so it changes with the verbs. The MCP server doesn't
serve it, since you never approved it, and it would push the withdrawn reasons
down its instructions.

## Where it came from

The validator was built in the technes repository, from the draft profile and the
Agent Skills specification alone, as the condition for declaring `technes/0.1`.
Its history is kept here. [docs/validator.md](docs/validator.md#what-was-read) says
what its builder read. [SPEC-FEEDBACK.md](SPEC-FEEDBACK.md) lists the 41 questions
it raised, which are settled, and six that the rest of the tool raised, which
aren't.

The technes README decides what the profile requires, not this tool.

## Development

`make test`, `make lint`, `make cross` and `make bundle`. The tests use a copy of the declared
README and specs in `internal/validate/testdata/profile`, which came from technes
under CC0.

After changing `skills/technes/SKILL.md`, run `go run ./cmd/technes skill install`
so the copy under `.claude/skills` follows; CI checks it. The `skill` command and
the `skills` package are copied from `episodes-cli`, which copied them from
`intentions-cli`. This is the family's fourth copy, and a shared module is due.

Pushing a `v*` tag runs `.github/workflows/release.yml`, which builds the
archives and the Desktop bundle with GoReleaser, publishes the release and updates the Homebrew cask.
`goreleaser release --snapshot --clean --skip=publish` tries it locally.

## License

[MIT](LICENSE).
