## Context

`particulars-cli`, `episodes-cli` and `intentions-cli` each embed an agent skill
and have `skill show` and `skill install`. The code is the same in all three,
with about 780 lines between `skills/skills.go` and `internal/cli/cmd_skill.go`,
and it has drifted a little: 28 to 77 lines differ between pairs. A source
comment in `episodes-cli` says that a shared module was deferred. `episodes` is
the closest model, since it has one skill. `particulars` and `intentions` have two
and a `--skill` flag.

technes is different in three ways:

- "Skill" is also what it stores. `technes show search-web` is one of the person's
  skills, and `technes skill show` would be the tool's own.
- Its MCP server's instructions open with withdrawn reasons, which the trial
  measured. The siblings append their skill to their instructions.
- What the skill must teach is mostly restraint. The CLI already refuses an act
  that the profile forbids, so the skill's work is judgement: when to offer, what
  to cite, and to leave the decision to the person.

## Goals / Non-Goals

**Goals:**

- One embedded `technes` skill, with the siblings' `skill show` and
  `skill install`, so that a person who knows one tool knows this one.
- A skill that teaches the two choices made in exploring the change: offer before
  drafting, and cite a URL where there is no claim to cite.
- A test that keeps the skill and the verbs in step.

**Non-Goals:**

- Serving the skill over MCP, or putting it in the server's instructions.
- A shared Go module for the family's skill commands.
- A verb that copies the person's own standing skills to where a harness loads
  them. That is a later feature, with a name other than `skill install`.
- A second skill, and the `--skill` flag that would come with it.
- Testing whether the skill changes what an agent does. That is for a repeat of
  the trial, as an arm of its own.

## Decisions

### D1. Copy from episodes-cli, not a shared module

The package and command are copied from `episodes-cli` with the names changed,
and its comment records where they came from. A shared module would touch three
released tools to start a fourth. *Alternative:* extract it now. Deferred, but a
fourth copy makes the case, and the README's development section will say so.

### D2. The verb is `skill`, and help says which skill

The siblings all use `skill`, and agents and scripts already call it. The
command's help opens by saying that this is the skill that teaches technes, and
that the person's own skills are `list` and `show`. *Alternative:* `guide` or
`teach`. Rejected: it would be the one tool in the family to differ, for a
confusion that the help text can settle.

### D3. Not served over MCP

The server says that it offers the person's standing practice, and nobody
approved this skill. At `skill://technes/SKILL.md` it would overlap with the
versions of a person's own skill called `technes`, as in feedback item 45.
Putting it in the instructions would push the withdrawn reasons down, and clients
cut instructions short: in one session, two of the siblings' instructions arrived
truncated. The MCP server also has no tool that writes, so most of the skill
wouldn't apply there. *Alternative:* serve it at a path no skill can have. Left
until a host is seen to need it.

### D4. A refused install exits 2

`episodes` refuses to overwrite a foreign file with exit 1 and the code
`conflict`. Here a refused write is 2, as everywhere else in technes. That is the
one place where the copy changes behaviour.

### D5. What the skill says, and how it is ordered

It opens with the stance: a harness drafts, the person decides, and a withdrawn
reason comes first. Then a loop, then sections in the order an agent meets them:

1. **Is this a skill?** A way of doing something that will recur. A fact is a
   claim and an event an episode.
2. **Offer.** Say what the skill would do and what it rests on, and wait for a
   yes. "Make that a skill" is a yes. A draft can't be taken back, and each is a
   decision for the person.
3. **Reasons.** `--rests-on` for a statement that can be withdrawn,
   `--drawn-from` for what happened. With `particulars`, record the claim and cite
   its id. Without it, cite the URL that states the rule, and say that `stale`
   can't check it. `--no-claims` only when nothing states it, and say so.
4. **Draft and try.** `--harness` the same each time, `--author` from
   `list --json`, and `trial` only for its own drafts.
5. **The person decides.** Ask them to run `technes decide`. Never run it, and
   never write a file under `skills/` or `acts/` by hand.
6. **A withdrawn reason.** Tell it first, say what still stands and who approved
   the skill, offer a new version, and leave the rest to the person.
7. **The command line.** Verbs, `--json`, exit codes, environment variables, and
   that no verb runs git.

Each rule has its reason beside it, briefly, so that the agent can apply it to a
case the text didn't foresee. It aims for about 8 KB, less than `episodes`.

*Why a URL rather than `--no-claims`:* a URL keeps a way back to the reason, which
is the point of the profile, even though nothing checks it. The profile allows
it: a skill meant to travel "can use a URL for the claim instead". `stale` already
reports such a reference as unchecked, and the skill tells the person so.

*Why offer first:* the profile lets a harness draft without asking. But a version
is never removed, so an eager agent would leave the person with a queue of
decisions about skills they never wanted.

### D6. `list --json` gives the person

The skill tells the agent to give `--author` as the workspace's person. Only
`show --json` gives it now, and only when there is a skill. Adding `person` to
`list --json` is the smallest change that works in an empty workspace.
*Alternative:* a `workspace` verb as the siblings have. More than this change
needs.

### D7. A test keeps the skill true

A test walks the cobra tree and checks each `technes <verb>` and its flags in the
skill's code spans and blocks, and that the exit codes and environment variables
listed are the tool's. Another checks, phrase by phrase, that the skill keeps
the teachings the spec requires, as `episodes` does in `TestSkillTeaches`. It
can't show that an agent follows them.

## Risks / Trade-offs

- [An agent drafts without offering anyway] → The skill gives its reason. The
  person still decides, and a draft that nobody wanted can be retired.
- [A URL reason is taken as checked] → The skill says it isn't, and `stale`
  counts it as unchecked every time.
- [The skill teaches running `decide` with a fake terminal] → A test fails if the
  skill's text names `decide` in anything but an instruction to the person.
- [It loads instead of `skill-creator`, or beside it] → The description says that
  this keeps a skill with its reasons and its standing, not how to write one well.
- [It reaches a trial cell and confounds the arms] → Cells load project settings
  only. The trial's README will say not to install it into a cell's project.
- [The copies drift further] → The comment names the source commit, and the
  family can extract a module when it next changes them all.

## Migration Plan

Nothing to migrate. After release a person runs `technes skill install`, or
`--user` for every project. Rollback is deleting the file.

## Open Questions

- Should the skill tell an agent to record each use of a skill as an episode, so
  that a later version can be drawn from it? The profile leaves that to episodes.
  The leaning is no, until episodes says when it should.
