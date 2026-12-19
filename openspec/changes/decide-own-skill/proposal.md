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
  drafted" even when the version was never anything else. It will say that they
  drafted it.
- **The refusal names the way.** `draft` without a harness points to
  `technes decide ./<dir>`.
- **Unchanged:** the format, `validate`, what `draft`, `trial` and `retire` write
  and refuse, and `decide` with a version or with nothing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `decisions`: the person can decide about a skill they wrote, from its directory.
- `cli-interface`: the refusal without a harness names `decide` with a directory.
- `reading`: a person's `drafted` act that is a version's first is told as a draft.
- `skill-distribution`: the `technes` skill says what to do with a skill that the
  person wrote.

## Impact

- **Code:** `internal/cli/decide.go` (the directory, the flags and the message),
  `internal/cli/write.go` (reason flags shared, the refusal),
  `internal/store/write.go` (a draft with a given standing and a check),
  `internal/practice/text.go` (the wording of a first act).
- **Docs:** README, the `technes` skill and its installed copy.
- **Other changes:** `decide-in-app-view` moves the decision message out of
  `internal/cli/decide.go`. Either can land first, and the second adapts. The app
  view takes versions only, so it doesn't gain directories.
- **Other repos:** none.
