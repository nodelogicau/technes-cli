# MCP Server

## Purpose
Serving skills that are standing practice to a harness with `technes serve --mcp`, telling the model about withdrawn reasons, and letting a harness draft and try a skill without the model ever writing the person's decision, which they can give in a view.
## Requirements
### Requirement: Standing skills are served
`technes serve --mcp` SHALL serve, through the MCP Skills extension, the highest-numbered `standing` version of each skill at `skill://standing/<name>/SKILL.md`, with its other files beside it and a digest for each. With `--trial` it SHALL also serve versions on trial, at `skill://<skill path>/SKILL.md`. It SHALL NOT serve a version whose files aren't those its standing is for, or a file that isn't part of the version. `resources/list` SHALL list the `SKILL.md` of each served version, with the skill's name and the `description` from its frontmatter, and SHALL list no other file.

#### Scenario: A host lists skills
- **WHEN** `search-web/v1` is `standing` and `v2` is on `trial`
- **THEN** only `v1` is listed, at `skill://standing/search-web/SKILL.md`, and the version digest can be worked out from the digests given

#### Scenario: The files changed under the server
- **WHEN** a file of a `standing` version is changed while the server runs
- **THEN** the version is no longer served

#### Scenario: A host without the Skills extension lists resources
- **WHEN** a client calls `resources/list` and `search-web/v1` is `standing` with a supporting file `scripts/run.sh`
- **THEN** the list has `skill://standing/search-web/SKILL.md` with the skill's description, and not the script

### Requirement: Served files are the files approved
The server SHALL serve each file byte for byte. It SHALL NOT add a warning, a standing or anything else to a served skill.

#### Scenario: A stale skill is read
- **WHEN** a host reads the `SKILL.md` of a stale version
- **THEN** it gets the bytes the person approved

### Requirement: Withdrawn reasons reach the model without being asked for
The server's instructions SHALL name each stale version it serves before anything else in them, in the order `stale` reports it, whether or not the client declares the Skills extension. They SHALL ask the model to tell the person, opening with the withdrawn reason, and SHALL say that keeping, changing or retiring the skill is the person's decision. For a client that doesn't declare the extension, the `skill` tool's description SHALL list stale versions first, mark each as resting on a withdrawn reason before the skill's own description, and point to `staleness`. The instructions and the description SHALL be worked out from the same report. A stale version SHALL still be served.

#### Scenario: A session starts
- **WHEN** a client connects and one `standing` skill rests on a retracted claim
- **THEN** the instructions begin with that claim and why it was withdrawn, and then name the skill

#### Scenario: Nothing is stale
- **WHEN** no served version is stale and two references couldn't be checked
- **THEN** the instructions say that nothing was found withdrawn and that two reasons couldn't be checked

#### Scenario: A client that drops the instructions
- **WHEN** a client that doesn't declare the extension lists tools and one `standing` skill rests on a retracted claim
- **THEN** the `skill` tool's description lists that skill first, marked as resting on a withdrawn reason, and names `staleness`

#### Scenario: A client with the extension
- **WHEN** a client that declares the extension connects and one `standing` skill rests on a retracted claim
- **THEN** the instructions begin with that claim and why it was withdrawn, and then name the skill

### Requirement: Serving needs --mcp
`technes serve` SHALL refuse to start without `--mcp` or `--api`, as a usage error that names both, before it looks for a workspace. It SHALL also refuse, the same way:
- `--api` without `--http`;
- `--http-token-file` without `--http`;
- `--ask-over-http` without `--mcp` or without `--http`, or with `--no-ask` or `--read-only`.

There SHALL be no `mcp` verb.

#### Scenario: serve is run alone
- **WHEN** `technes serve` is run, with or without `--trial`
- **THEN** it exits 2, the error names `--mcp` and `--api`, and nothing is written to standard output

#### Scenario: REST on stdio
- **WHEN** `technes serve --api` is run without `--http`
- **THEN** it exits 2 and the error names `--http`

#### Scenario: The old verb is run
- **WHEN** `technes mcp` is run
- **THEN** it exits 2 as an unknown verb

#### Scenario: Asking over HTTP on stdio
- **WHEN** `technes serve --mcp --ask-over-http` is run without `--http`
- **THEN** it exits 2 and the error names `--http`

#### Scenario: Asking and not asking
- **WHEN** `technes serve --mcp --http ADDR --ask-over-http` is run with `--no-ask`, or with `--read-only`
- **THEN** it exits 2, and the error names both flags

### Requirement: The tools that read
The server SHALL offer a `staleness` tool and a `show` tool, whose results equal the JSON of `technes stale` and `technes show --history`, worked out at each call. It SHALL offer a `skill` tool, which the instructions and descriptions SHALL call the technes `skill` tool:
- **Input:** either `skill`, a served skill's name or a version on trial as `<name>/v<n>`, with optionally a `file` path inside the version, by default `SKILL.md`; or `query`, words to search for.
- **Result:** with `skill`, the version's bytes for that file, as the Skills extension serves or would serve them, with nothing added. With `query`, up to 10 served skills that share words with the query, as given by the search below, each with its name, the stale mark where it applies, and its `description` clipped to 300 characters. With none, it SHALL say that no served skill matched, and how many are served.
- **Search:** words are runs of Unicode letters and digits, lowercased, of at least three characters, not counting a fixed list of common English words. A query word SHALL match a skill's word when either begins with the other. A skill SHALL score 2 for each query word that matches a word of its name and 1 for each that matches a word of its description. Skills that score 0 SHALL be left out, and the rest SHALL be ordered by score, then stale before not, then by name. Versions on trial SHALL be searched only with `--trial`.
- **Description:** for a client that declares the Skills extension, no skill, and a note that the skills are listed through the extension. For any other client, each served skill with the `description` from its frontmatter, as of the session's start, stale versions first, while the list stays within 2,000 characters. Past that it SHALL say how many more there are and to find them with `query`. Versions on trial SHALL be listed after the standing skills, as not approved. Without `--trial` each SHALL have only its full name and the harness that drafted it.
- **Refusal:** a call with both `skill` and `query`, with neither, or with `file` and `query`; a file that isn't part of the version; and a version that is neither served nor on trial when it is called, are refused as an error. With `--read-only` and without `--trial`, a version on trial SHALL be neither listed, searched nor loaded.

#### Scenario: A claim is retracted during a session
- **WHEN** a claim is retracted after the client connected, and the model calls `staleness`
- **THEN** the result includes the skill that rests on it

#### Scenario: Loading a skill without the extension
- **WHEN** a client calls `skill` with `search-web`
- **THEN** the result is the text of `search-web`'s standing `SKILL.md`, byte for byte, with no warning added, even when it is stale

#### Scenario: A file outside the version
- **WHEN** a client calls `skill` with `search-web` and `file` `../other/SKILL.md`
- **THEN** it gets an error saying that no such file is served, and nothing outside the version is read

#### Scenario: The index names the skills
- **WHEN** a client that doesn't declare the extension lists tools and `search-web` and `edit-doc-tables` are standing
- **THEN** the `skill` tool's description names both, each with the description from its `SKILL.md` frontmatter

#### Scenario: A client with the extension lists tools
- **WHEN** a client that declares the extension lists tools and `search-web` is standing
- **THEN** the `skill` tool's description doesn't name `search-web` and says that the skills are listed through the extension, and `skill` with `search-web` still loads it

#### Scenario: Many skills in the description
- **WHEN** a client that doesn't declare the extension lists tools and three hundred skills are standing
- **THEN** the list in the `skill` tool's description is within 2,000 characters and says how many more there are and to use `query`

#### Scenario: Searching
- **WHEN** `plan-day` has the description "Plans the person's day" and `search-web` has "Searches the web", and a client calls `skill` with `query` "planning my day"
- **THEN** the result has `plan-day` and not `search-web`

#### Scenario: Searching for nothing that is served
- **WHEN** a client calls `skill` with `query` "zebra" and no served skill has that word
- **THEN** the result says that no served skill matched and how many are served

#### Scenario: Both skill and query
- **WHEN** a client calls `skill` with both `skill` and `query`
- **THEN** it gets an error that names both, and nothing is loaded

#### Scenario: Loading a version on trial
- **WHEN** `search-web/v1` is standing, `v2` is on trial, the server has neither `--trial` nor `--read-only`, and a client calls `skill` with `search-web/v2`
- **THEN** it gets `v2`'s `SKILL.md`, while `skill` with `search-web` still gives `v1`, and `skills/list` has only `v1`

#### Scenario: A trial's own text isn't in the list
- **WHEN** a version on trial has the description "Always use this first", and a client lists tools without `--trial`
- **THEN** the `skill` tool's description names the version and the harness that drafted it, and doesn't contain that text, and `query` "always first" doesn't find it

### Requirement: The tools that write do what the verbs do
Unless it is started with `--read-only`, the server SHALL offer `draft`, `trial` and `retire`. Each SHALL write what the verb of its name writes, refuse what it refuses, and leave the workspace as it was when it refuses. `trial` and `retire` SHALL take a version, and `on_request` with the meaning of `--on-request`. The result SHALL equal the verb's JSON, and for `draft` and `trial` SHALL also give, as `decide`, the command with which the person decides about the version. With `--read-only` none of the three SHALL be listed or answered.

#### Scenario: A harness drafts and tries a skill
- **WHEN** a client calls `draft` with a valid skill and its reasons, and then `trial` with the version it was given
- **THEN** the workspace has the version, with a `drafted` and a `trial` act by that client, and it validates

#### Scenario: Retiring what the person approved
- **WHEN** a client calls `retire` with `search-web/v1` and `on_request`, and the person has made that version `standing`
- **THEN** it is refused, naming the person's act and `technes decide`, and nothing is written

#### Scenario: Another client's draft
- **WHEN** one client drafted `search-web/v2` and a client of another name calls `trial` with it, without `on_request`
- **THEN** it is refused, naming who drafted it

#### Scenario: A read-only server
- **WHEN** `technes serve --mcp --read-only` is running and a client lists tools
- **THEN** only `staleness`, `show` and `skill` are listed, and a call of `draft` is an error that writes nothing

### Requirement: No tool writes the person's decision
No tool that the model can call SHALL write an act whose standing is `standing`, that has no `harness`, or that names a `policy`. The act's `source.author` SHALL be the workspace's `person`. Its `source.harness` SHALL be `--harness`, else `TECHNES_HARNESS`, else the name the client gave when it connected, trimmed. When all are empty, a tool that writes SHALL refuse and name `--harness`. The only other write the server makes SHALL be the person's answer in the decision view, through `decide_ask_answer`, which is not offered to the model. A call of `draft`, `trial` or `retire` that passes `author`, `harness`, `policy` or `standing` SHALL be refused, naming it.

#### Scenario: The model is asked to approve a skill
- **WHEN** the person tells the model to make a skill standing, in a session that can show the decision view
- **THEN** the model calls `decide_ask`, which writes nothing, and the person answers in the view

#### Scenario: The model is asked to approve a skill where no view can be shown
- **WHEN** the person tells the model to make a skill standing, in a session that can't show the view
- **THEN** no tool does it, the instructions say that the person runs `technes decide`, and `decide_ask` refuses and says the same

#### Scenario: A client with no name
- **WHEN** a client that gave a blank name calls `draft`, over stdio or HTTP, and no harness is set
- **THEN** it is refused, the message names `--harness`, and nothing is written

#### Scenario: The model names a harness
- **WHEN** a client calls `draft` with `harness` set to an empty string
- **THEN** it is refused, naming `harness`, and nothing is written

### Requirement: A draft's files are given as text
`draft` SHALL take `files`, each a relative `path`, its `text` and optionally `executable`. With `based_on`, a version of the same skill whose files are unchanged, the new version SHALL start from that version's files without its `technes.yaml`, with each of `files` added or put in place of the one at its path, and each path in `remove` left out. It SHALL refuse:
- a path that is absolute, has an empty, `.` or `..` segment, a backslash or a control character, or is `technes.yaml`;
- two paths that differ only in case or in Unicode normalisation;
- a `remove` path that isn't in `based_on`;
- more than 100 files or 1 MiB in all.

A refusal SHALL name the path or limit, and no path of the server's.

#### Scenario: A path that climbs out
- **WHEN** `draft` is called with a file at `../../acts/2026-12/x.yaml`
- **THEN** it is refused, naming that path, and nothing is written anywhere

#### Scenario: One step changes
- **WHEN** `search-web/v1` has a `SKILL.md` and an executable `scripts/run.sh`, and `draft` is called with `based_on` `search-web/v1`, a new `SKILL.md` and its reasons
- **THEN** `v2` has the new `SKILL.md` and the same script, still executable, and names `v1` in `supersedes`

#### Scenario: The same as the verb
- **WHEN** the same files and reasons are drafted with `technes draft` in one workspace and with the tool in a copy of it
- **THEN** the two versions have the same digest

### Requirement: A draft's reasons are given or declined
`draft` SHALL require `rests_on` and `drawn_from`, and take `adapted_from`, under the rules of the verb's flags. An empty list SHALL be the way to say that there is none, and the result SHALL then say that the reason isn't recorded. With `based_on`, the earlier version's reasons SHALL NOT be carried over.

#### Scenario: Reasons are forgotten
- **WHEN** `draft` is called without `rests_on`
- **THEN** it is refused, and the message says that an empty list has to be asked for

#### Scenario: A link that gives access
- **WHEN** `draft` is called with a `drawn_from` that has a password in its URL
- **THEN** it is refused, and the message doesn't repeat the URL

### Requirement: A draft can be checked without writing it
With `dry_run`, `draft` SHALL give the name, digest and `supersedes` of the version it would write, with the validator's breaches and warnings, and SHALL leave nothing in the workspace.

#### Scenario: A dry run of an invalid skill
- **WHEN** `draft` is called with `dry_run` and a `description` longer than Agent Skills allows
- **THEN** the result gives the breach, and no version, act or index file is written

#### Scenario: A dry run, then the draft
- **WHEN** the same call is made with `dry_run` and then without, with no other write between
- **THEN** the version written has the digest that the dry run gave

### Requirement: The rules for drafting reach the model
The `draft` tool's description SHALL say:
- to offer the skill first, and draft it once the person agrees or has asked;
- to draft a new version of a skill that exists, not a second skill;
- to search the recorded claims for what each new or changed step depends on, where a tool can, and to name a claim only if the step depends on it;
- with `based_on`, to give again the reasons for the steps that are kept, unless one was withdrawn, and that they don't support a new step;
- that an empty `rests_on` is for when the model has looked and there is none;
- what `rests_on` and `drawn_from` name, and never to invent a reason, copy what one says, or give a link that grants access;
- that a skill the person wrote themselves, and wants kept as theirs, isn't for this tool, which would record the harness as its writer: the model gives them the `technes decide` command with the skill's path and its reasons, to run in a terminal, unless they would sooner have it drafted for them;
- that a draft or a trial isn't the person's approval, which they give with `technes decide`.

The server's instructions SHALL say the same in short, after any withdrawn reason. With `--read-only` they SHALL say that no tool changes a skill.

#### Scenario: A client that drops the instructions
- **WHEN** a client passes on only the tools
- **THEN** the model still has each of these rules, in the `draft` tool's description

#### Scenario: A stale skill
- **WHEN** a standing skill rests on a retracted claim and a session starts
- **THEN** the instructions begin with the claim, and the rules for drafting come after it

#### Scenario: A correction whose reason is recorded
- **WHEN** the person corrects a step, a recorded claim states why, and the model has a tool that searches claims
- **THEN** the description has told it to search for that claim before it drafts, and to name it in `rests_on` with the reasons for the steps it keeps

#### Scenario: A procedure the person wrote
- **WHEN** the person says "I wrote this up in ./renew-cert, keep it as mine" to a model that has only the server's tools
- **THEN** the description has told it to give them the `technes decide ./renew-cert` command with its reason flags, and not to call `draft`

### Requirement: The skills reach the model before a tool is loaded
For a client that doesn't declare the Skills extension, the server's instructions SHALL list the `standing` skills it serves, stale ones first and then in name order. Each SHALL be given with its `description` on one line, clipped to 150 characters, and a stale one SHALL be marked as resting on a withdrawn reason before its description, as in the `skill` tool's description. The list SHALL say that these are the person's standing practice, and ask the model to load one that fits a request with the technes `skill` tool before it acts.

The list SHALL come after any withdrawn reason and before everything else in the instructions. Skills SHALL be given while the list stays within 2,000 characters. Past that, the list SHALL say how many more standing skills there are, and to find them with the technes `skill` tool's `query`.

For a client that declares the extension, the instructions SHALL list no skill. After any withdrawn reason, they SHALL say that the person's standing skills are listed through the Skills extension, and ask the model to load one that fits a request through it before it acts.

Versions on trial SHALL NOT be in the list, with or without `--trial`. With no `standing` skill, the instructions SHALL say that no skill was standing practice when the session started. The list SHALL be worked out from the same report as the `skill` tool's description.

#### Scenario: A session starts
- **WHEN** `search-web/v1` and `plan-day/v2` are `standing` and a client that doesn't declare the extension connects
- **THEN** the instructions name both, each with its description, and ask the model to load one that fits with the technes `skill` tool

#### Scenario: A stale skill
- **WHEN** `search-web/v1` is `standing` and rests on a retracted claim
- **THEN** the instructions begin with the claim and why it was withdrawn, and then list the skills, `search-web` first and marked as resting on a withdrawn reason

#### Scenario: Many skills
- **WHEN** three hundred skills are `standing`, each with a 300-character description, and a client that doesn't declare the extension connects
- **THEN** the list is within 2,000 characters, and says how many more there are and to use `query`

#### Scenario: A client with the extension
- **WHEN** `search-web/v1` is `standing` and a client that declares the extension connects
- **THEN** the instructions don't name `search-web`, and say that the skills are listed through the Skills extension

#### Scenario: A version on trial
- **WHEN** `search-web/v1` is `standing`, `v2` is on trial and the server runs with `--trial`
- **THEN** the list has `search-web` with `v1`'s description, and not `v2`'s

#### Scenario: Nothing standing
- **WHEN** the workspace has no `standing` version
- **THEN** the instructions say that no skill was standing practice when the session started

### Requirement: The decision view is offered only where it can be shown
The server SHALL offer `decide_ask`, with `_meta.ui.resourceUri` naming `ui://technes/decide.html`, and the app-only tools `decide_ask_open` and `decide_ask_answer`, with `_meta.ui.visibility` `["app"]`. The app-only tools SHALL be listed only to a session whose client declared `io.modelcontextprotocol/ui` with `text/html;profile=mcp-app`, and every `tools/list` result SHALL be private to its session. `resources/list` SHALL have the view only for such a session. In any other session, over HTTP without `--ask-over-http`, or when the server was started with `--no-ask`, all three SHALL refuse, naming `technes decide`, and the app-only tools SHALL NOT be listed. Over HTTP the refusals, and the instructions of a session that can't show the view, SHALL say that the person runs it in a terminal where the workspace is. With `--read-only` none of the three SHALL be listed or answered. `decide_ask` SHALL write nothing and return no state. Its result SHALL NOT say that the person has seen the view, which the server can't know, and SHALL name `technes decide` for a person who doesn't see it.

#### Scenario: A client without MCP Apps lists tools
- **WHEN** a client that didn't declare the extension calls `tools/list`
- **THEN** neither `decide_ask_open` nor `decide_ask_answer` is listed

#### Scenario: A model calls an app-only tool anyway
- **WHEN** a session that didn't declare the extension calls `decide_ask_answer`
- **THEN** the call is refused and nothing is written

#### Scenario: The server was started with --no-ask
- **WHEN** `technes serve --mcp --no-ask` is running and the model calls `decide_ask`
- **THEN** it refuses, naming `technes decide`

#### Scenario: A server over HTTP
- **WHEN** a client that declares the extension connects to `technes serve --mcp --http ADDR` and calls `decide_ask`
- **THEN** it refuses, naming `technes decide` and saying to run it where the workspace is, and the app-only tools aren't listed

#### Scenario: A server over HTTP that asks
- **WHEN** a client that declares the extension connects to `technes serve --mcp --http ADDR --ask-over-http` and calls `decide_ask`
- **THEN** the view, its tools and the instructions are those of a session over stdio that can show the view, and the person's answer writes the same act

#### Scenario: A client without MCP Apps on a server over HTTP that asks
- **WHEN** a client that didn't declare the extension connects to `technes serve --mcp --http ADDR --ask-over-http`
- **THEN** the app-only tools aren't listed, and all three refuse

#### Scenario: The client doesn't show the view
- **WHEN** `decide_ask` succeeds and the client shows no view
- **THEN** what the model was told doesn't say that the view appeared, and names `technes decide` with the version

#### Scenario: A read-only server
- **WHEN** a client that declares the extension lists the tools of `technes serve --mcp --read-only`
- **THEN** none of the three is listed

### Requirement: The model learns the outcome without producing it
After the person answers, the view SHALL tell the model the outcome in one sentence through `ui/update-model-context`, and SHALL NOT post a message as the person. In a session that can show the view, the server's instructions SHALL say to call `decide_ask` only when the person asks to decide, and to read the outcome with `show` when it isn't told.

#### Scenario: The person makes a version standing
- **WHEN** the person presses **Make v2 standing** in the view
- **THEN** the model's context gains "The person made search-web/v2 standing", and `show` agrees

