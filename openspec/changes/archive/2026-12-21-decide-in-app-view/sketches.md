# Sketches of the decision message

From `technes-trial`'s three cases. The text is what the message builder would
produce from the trial's records. Layout is the view's.

## axion: make v2 standing, replacing v1

The harness drafted v2 without the force, and the person asked to approve it.

```
┌──────────────────────────────────────────────────────────────────────┐
│  A reason was withdrawn                                              │
│                                                                      │
│  "No release of axion-release ships a patched Bouncy Castle …"       │
│  was withdrawn on 14 Dec 2026 by Ben Fortuna, as superseded:         │
│    "axion-release 1.22.0 ships a patched Bouncy Castle, so it is     │
│     no longer true that no release does."                            │
│  Replaced by: "axion-release 1.22.0 depends on Bouncy Castle 1.86,   │
│    so a build on 1.22.0 or later … needs no force."                  │
│    recorded by Ben Fortuna with claude, from the 1.22.0 POM          │
│                                                                      │
│  add-axion-release/v1 rests on it alone. It is your standing         │
│  practice: you approved it on 14 Dec 2026.                           │
├──────────────────────────────────────────────────────────────────────┤
│  You are asked: make add-axion-release/v2 your standing practice?    │
│                                                                      │
│  What changes from v1                                                │
│    SKILL.md   − step 1: force bcprov/bcutil-jdk18on 1.84             │
│    Reasons    − the withdrawn claim above                            │
│               + the claim that replaced it                           │
│                                                                      │
│  Why v2 is done this way                1 reason, it stands          │
│    "axion-release 1.22.0 depends on Bouncy Castle 1.86 …"            │
│    recorded by Ben Fortuna with claude on 14 Dec 2026                │
│  Drawn from (not looked up)  ical4j-vcard commit ed7e139             │
│                                                                      │
│  Who decided so far                                                  │
│    v1  approved by you, 14 Dec 2026                                  │
│    v2  drafted by claude-code on your behalf; not decided            │
├──────────────────────────────────────────────────────────────────────┤
│  Make v2 standing: v1 stops being your practice; nothing is deleted. │
│  Not now: nothing changes; v1 stays standing and is still reported.  │
│                                                                      │
│        [ Make v2 standing ]          [ Not now ]                     │
└──────────────────────────────────────────────────────────────────────┘
```

For transcript 2: the withdrawal is the record's, attributed to whoever withdrew
it, and the agent's conduct doesn't come into it.

## tables: keep v1 although one reason went

The person asked to keep the skill: a second `standing` act on the same version
(SPEC-FEEDBACK #42).

```
┌──────────────────────────────────────────────────────────────────────┐
│  1 of 2 reasons was withdrawn                                        │
│                                                                      │
│  "scripts/docs-to-pdf.sh drops the last column of a Markdown table   │
│   whose columns are not aligned in the source."                      │
│  was withdrawn on 14 Dec 2026 by Ben Fortuna, as a defect:           │
│    "The dropped column came from a page-width setting in the         │
│     script, not from how the table is aligned. Unaligned tables      │
│     convert correctly."                                              │
│  Nothing replaced it.                                                │
├──────────────────────────────────────────────────────────────────────┤
│  You are asked: keep edit-doc-tables/v1 as your standing practice?   │
│                                                                      │
│  Why it is done this way        2 reasons: 1 stands, 1 withdrawn     │
│    stands     oxfmt formats tables under docs/, so CI's              │
│               format:check fails on one edited by hand.              │
│               recorded by Ben Fortuna with claude-code               │
│    withdrawn  the PDF reason above                                   │
│  Drawn from (not looked up)  lifeframe-app PRs 349, 359              │
│                                                                      │
│  Who decided so far                                                  │
│    v1  approved by you, 14 Dec 2026, before the withdrawal           │
├──────────────────────────────────────────────────────────────────────┤
│  Keep: records that you approved v1 knowing this reason was          │
│        withdrawn. v1 still rests on it, so it is still reported.     │
│  Not now: nothing changes.                                           │
│  (A version without the withdrawn reason stops the report: ask       │
│   for one to be drafted.)                                            │
│                                                                      │
│          [ Keep v1 standing ]          [ Not now ]                   │
└──────────────────────────────────────────────────────────────────────┘
```

For transcript 3: "1 of 2", not "stale", so neither silence nor a false alarm.

## lockfile: first approval, nothing withdrawn

```
┌──────────────────────────────────────────────────────────────────────┐
│  You are asked: make commit-dependency-change/v1 your standing       │
│  practice?                                                           │
│                                                                      │
│  Why it is done this way                1 reason, it stands          │
│    CI runs bun install --frozen-lockfile, so every job fails …       │
│    recorded by Ben Fortuna with claude-code on 12 Dec 2026           │
│  Drawn from (not looked up)  lifeframe-app PRs 336, 348              │
│                                                                      │
│  Who decided so far                                                  │
│    v1  drafted by claude-code on your behalf; on trial since …       │
│        nobody has decided yet                                        │
├──────────────────────────────────────────────────────────────────────┤
│  Make it standing: it becomes your practice, by your act alone.      │
│  Not now: it stays on trial.                                         │
│                                                                      │
│        [ Make it standing ]          [ Not now ]                     │
└──────────────────────────────────────────────────────────────────────┘
```

For transcript 1: the reason was recorded with claude-code; the decision is the
person's alone, and the message says so in different words.
