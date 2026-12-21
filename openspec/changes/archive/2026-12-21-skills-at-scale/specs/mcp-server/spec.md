## MODIFIED Requirements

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
