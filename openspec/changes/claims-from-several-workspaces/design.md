## Context

`internal/claims.Lookup` has one optional `Claims` path. For each reference in
the form of a claim or synthesis id it runs `particulars show <id> --json`,
adding `--workspace <Claims>` when one was given, in the technes workspace's
root. Exit 5 or a timeout sets a sticky reason that ends every later lookup;
exit 3 makes the reference unresolved, "particulars has no such claim in its
workspace".

A particulars id is a prefixed UUIDv7, so the same id in two workspaces is the
same record: a copy, through a clone or a fork, or a workspace that was split.
Copies can differ when one has pulled a retraction and the other hasn't.

## Goals / Non-Goals

**Goals:**
- Look up a bare id in every workspace the person names.
- Never let a retraction in one workspace be hidden by a copy that hasn't seen
  it.
- Keep the output for one workspace as it is.

**Non-Goals:**
- Qualified references, which wait for DKF to define a claim URN.
- Workspaces reached over MCP or HTTP.
- Remembering where an id was found between runs.

## Decisions

### 1. Several `--claims`, and a list in `TECHNES_CLAIMS`

`--claims` becomes repeatable. `TECHNES_CLAIMS` is split with
`filepath.SplitList`. The flag replaces the variable, as now; they aren't
merged. Each path is made absolute, and a workspace whose root, as
`particulars workspace` gives it, was already given is dropped. With
none, the lookup runs without `--workspace` in the technes root, so
`particulars` finds its own, as now.

*Instead:* a list in `technes.yaml`. Rejected: paths are per machine, and the
technes workspace travels. A config file under the user's home is left until a
person has too many to type.

### 2. Ask every workspace, in parallel

For each id, one `particulars show` per workspace, run together, each with the
existing 10-second timeout. Stopping at the first hit would hide a
disagreement, and make the answer depend on the order the workspaces were
given.

Each workspace keeps its own sticky failure. Exit 5 (no workspace there) or a
timeout sets it aside for the rest of the run, and the others are still asked.
The fallback from `show` to `lineage` is decided once for the command, since
every workspace runs the same `particulars`.

### 3. Each workspace is named by its id and root

Before the first lookup, `particulars workspace --json --workspace <path>` is
run once for each path given, which gives its `id` and `root`. technes doesn't
read `dkf.yaml` itself. A clone keeps its `id`, so two roots can share an id;
the root is what tells them apart. Text names a workspace by the base name of
its root.

### 4. Combining the answers

Each workspace answers one of: stands, withdrawn, unavailable (redacted),
not found (exit 3), or failed. They combine in this order:

| Answers | Reason |
|---|---|
| any withdrawn | **withdrawn**, with the first withdrawal's details, naming every workspace that withdrew it and every one where it stands |
| any stands | stands |
| any unavailable | unavailable |
| all not found | unresolved: no workspace of the N asked has it |
| some not found, some failed | unresolved, naming the ones that couldn't answer |

Withdrawn wins because staleness is only ever reported, never acted on. A
false alarm costs the person a look; a hidden retraction costs the decision.
The trial showed the second: a reader kept a skill with confidence 5 because it
never learned of the retraction. "What can't be checked isn't called
withdrawn" still holds, because here a workspace that holds the claim did say
so. technes can't tell which copy is the keeper's; the person can, so the
report names both.

Stands wins over unavailable because the content exists in one copy. When
several withdrawals differ, the earliest is given first and every one is listed
in `found_in`.

*Instead:* unresolved when copies disagree. Rejected: it hides a real
retraction. *Or* the first workspace given decides. Rejected: the order of
flags would become a policy nobody chose.

### 5. Output

`Reason` gains `found_in`, present only when more than one workspace was
asked:

```json
"found_in": [
  {"id": "01a0227c-…", "root": "/…/ical4j-knowledge", "status": "withdrawn"},
  {"id": "01a027d0-…", "root": "/…/particulars-personal", "status": "stands"}
]
```

A workspace that didn't have the id is left out; one that failed is listed
with `status` `unresolved` and its `why`.

The stale line for a disagreement:

```
Claim clm_… was retracted in ical4j-knowledge on 14 Dec 2026: <reason>.
particulars-personal still has it standing.
```

`show` adds ", in ical4j-knowledge" after who recorded a reason. With one
workspace, neither changes.

### 6. Messages

The exit-3 reason becomes "no workspace of the 3 asked has it" when several
were asked, and stays "particulars has no such claim in its workspace" for
one. The exit-5 message names the workspace that has no `dkf.yaml`.

## Risks / Trade-offs

- [Lookups multiply: reasons × workspaces] → They run in parallel, and each id
  is looked up once per run, as now. The MCP server builds its instructions
  once per session.
- [A stale fork can raise a false alarm] → The report names the workspace
  that withdrew it and the one where it stands, so the person sees it's a copy.
  Removing the stale copy from `--claims` ends it.
- [Withdrawn-wins reads "whoever keeps it" one way] → Recorded in
  `SPEC-FEEDBACK.md` as an open question for the next technes version.
- [Too many processes for a large practice] → Parallelism is bounded by a
  small pool, say eight at once.

## Open Questions

- The size of the pool in decision 2's parallel lookups. Eight is a guess;
  the real cost is one `particulars` start-up each, which the tests can measure.
- Whether a path given that isn't a workspace should refuse the verb (exit 5)
  or only be set aside. The design sets it aside, so one bad entry in
  `TECHNES_CLAIMS` doesn't stop a report, and the report names it.
