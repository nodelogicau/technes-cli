## Why

A person can't record a version of a skill that they wrote themselves
([#12](https://github.com/nodelogicau/technes-cli/issues/12)). `draft` needs a
harness, and `decide` takes only a version that is already in the workspace. The
profile allows it: an individual who performs an act by hand is its `author`, and
the act needs no `harness` (*`ACT`*). Since nodelogicau/technes#8 its *The
Problem* also gives a person's own procedures a place, such as a certificate
renewal that comes round once a year.

Today the way round it is to copy the skill into `skills/<name>/v<n>/<name>/`,
write its `technes.yaml` by hand and run `decide`. That was tried on a first
version and gives a valid workspace, but a later version also needs `supersedes`
with the right digest, and nothing checks the files before they are in place.

The refusal in `draft` is right and stays. A harness that forgot the flag would
otherwise write what looks like the person's own act.

## What Changes

- **`technes decide <dir>`** takes an ordinary skill directory, written as a path
  (`./search-web`, `../search-web` or absolute). It shows the skill as the version
  it would become, with its reasons, and asks for its standing: `standing`,
  `trial` or `drafted`. The answer writes the version and one act by the person.
- **The same guard as before:** it needs a terminal, and no option gives the
  answer. Any other answer writes nothing, and no version is left behind.
- **Reasons are given or declined** with the flags `draft` has: `--rests-on` or
  `--no-claims`, `--drawn-from` or `--no-episodes`, and `--adapted-from`. They are
  refused with anything but a directory.
- **It says what the answer means.** The person's answer is a decision, even when
  it is `drafted`, so no harness can put that version on trial or retire it
  afterwards. The question says so.
- **A first act reads as one.** `show` says that a person "set it back to
  drafted" even when the version was never anything else, and the decision message
  says "Drafted by you" and then "Set back to drafted by you" of the same act.
  Both will say once that they drafted it.
- **The refusal names the way.** `draft` without a harness points to
  `technes decide ./<dir>`.
- **A model leaves it to them.** The MCP `draft` tool, the server's instructions
  and the `technes` skill say that a skill the person wrote and wants kept as
  theirs is recorded with `technes decide` and its path. Through `draft` it would
  be recorded as the harness's.
- **Unchanged:** the format, `validate`, what `draft`, `trial` and `retire` write
  and refuse, and `decide` with a version or with nothing. `decide_ask` still
  takes versions only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `decisions`: the person can decide about a skill they wrote, from its directory,
  and the decision message can be built from that directory and the reasons given
  with it.
- `cli-interface`: the refusal without a harness names `decide` with a directory.
- `reading`: a person's `drafted` act that is a version's first is told as a draft.
- `mcp-server`: the rules for drafting cover a skill that the person wrote.
- `skill-distribution`: the `technes` skill says what to do with one.

## Impact

- **Code:** `internal/cli/decide.go` (the directory, the flags and the question),
  `internal/practice/message.go` (a message about a version that isn't in place,
  and the wording of a first act), `internal/practice/text.go` (the same wording),
  `internal/store/write.go` (what `Preview` returns, and a draft with a given
  standing and a check), `internal/cli/write.go` (reason flags shared, the
  refusal), and `internal/mcp/write.go` and `server.go` (wording only).
- **Docs:** README, the `technes` skill and its installed copy. The skill is at
  9,999 of its 10,000 bytes, so what is added needs as much cut.
- **Builds on:** `draft-over-mcp`, which added `store.Preview`, and
  `decide-in-app-view`, which gave the terminal and the view one message.
- **Other repos:** none. technes-bench can show whether the new wording changes
  what an agent does.
