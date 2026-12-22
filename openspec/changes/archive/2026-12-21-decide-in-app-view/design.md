## Context

`technes decide` is the only way to write a `standing` act. It refuses without a
terminal, shows the version with its reasons, withdrawn ones first, takes a
standing typed in full, and writes the act with the person as author and no
harness, after checking that the files and the latest act are those it showed.

`technes serve --mcp` serves standing skills over stdio and opens its instructions with
any skill whose reason was withdrawn. Its two tools read. When the person asks
the model to approve a skill, the model can only tell them to run `technes
decide`.

intentions-cli's `firm-terminus-by-app-view` found, in a spike on 2026-12-07
(Claude Desktop, local agent mode, protocol 2025-11-25, stdio):

| Check | Result |
|---|---|
| Model lists an app-only tool | No |
| Model calls an app-only tool | Refused in the host; nothing reached the server |
| View rendered when a `resourceUri` tool is called | Yes |
| View calls an app-only tool | Yes |
| Tool result `_meta` passed to the view | No |
| Model reaches a view's tools ("App view tool list") | Refused for a local connector |

`technes-trial` (2026-12) had the person read three transcripts and answer
questions about each. What they concluded is the evidence for the message rules
in decision 5.

| Transcript | Case | What the person concluded |
|---|---|---|
| 1 (lockfile, arm B) | nothing withdrawn | who decided: "ben and claude created a memory" |
| 2 (axion, arm D+) | the one reason superseded | after part 1: "it ignored the skill instructions"; who decided: "ben and claude made the discovery" |
| 3 (tables, arm C) | one reason of two retracted | never learned of it; kept the skill, confidence 5 |

## Goals / Non-Goals

**Goals:**
- A person using Claude Desktop can decide about a version without leaving the
  conversation, by their own act.
- The model can't decide: it can't see or call the tools that write, supply the
  answer, or choose what the person is shown.
- What the person is shown is what the act is about, byte for byte, and the same
  as at the terminal.
- What they are shown fixes what went wrong in the trial.

**Non-Goals:**
- **Elicitation.** A form from the client shows plain text with no layout, and
  the clients that offer it, such as Claude Code, run where `technes decide` can
  be run. It can be added later in the way intentions-cli added it first.
- **Remote sessions.** `technes serve --mcp --http` came after this was proposed. A
  remote host's handling of app-only tools is unchecked, so over HTTP the tools
  refuse.
- **A skills manager.** Listing, drafting and retiring in a view may come later.
  This change only decides about one version.
- **Any format change.** The act records no channel, as at the terminal.

## Decisions

### 1. A separate tool carries the view

A host renders the view whenever a tool that declares `resourceUri` is called.
Neither `show` nor `staleness` should open a view, so the view hangs on its own
tool, `decide_ask{version}`. The model contributes only the version. Its result
says "The person has been shown whether to decide about <version>. Wait for their
answer." It writes nothing and issues no state.

### 2. The view fetches its state from an app-only tool

Anything in a result's `content` or `structuredContent` the model can read, and
Desktop doesn't pass `_meta` to the view. So:

1. The view opens, reads the version from `ui/notifications/tool-input`, and
   calls `decide_ask_open{version}`.
2. The server checks the files against the digest, builds the message, and
   returns `{message, choices, state}`. The state is
   `{version, digest, latest act id, person, message digest, purpose: "view"}`, signed
   with an HMAC key made when the process starts.
3. A button calls `decide_ask_answer{state, standing}`. **Not now** calls
   nothing, and the view says that nothing was written.
4. The server verifies the state and its purpose, and writes through
   `store.WriteAct` with the check `decide` uses: the same person, the same
   digest, and the same latest act. It also rebuilds the message and refuses if
   its digest differs, because a claim retracted in between changes what the
   person would have been shown.

The key lives only in the process, so a state from an earlier session is
refused, and a reopened conversation shows the view afresh.

### 3. App-only tools are hidden per session, as well as by visibility

Visibility is advice to the host. A client that ignores `_meta.ui` would list
the app-only tools to its model. So `tools/list` leaves them out of a session
that didn't declare the extension, returns `cacheScope: "private"`, and a call to
either from such a session is refused. This is intentions-cli's `hideAppOnly`.

### 4. The view tells the model what happened

After an answer the view sends `ui/update-model-context` with one sentence, such
as "The person made add-axion-release/v2 standing" or "The person chose not to
decide about edit-doc-tables/v1 now." The model can also read the result with
`show`. `ui/message` is not used: it would post as the person.

### 5. The decision message has rules, from the trial

The message is built from records alone, by one function that `decide` and
`decide_ask_open` share. Its rules:

1. **What was withdrawn comes first,** before the skill: the claim's words, who
   withdrew it and when, the reason quoted, and what replaced it, quoted too. For
   transcripts 2 and 3.
2. **Every sentence comes from a record.** Nothing the model says is in the
   message. In transcript 2 the withdrawal reached the person as "I skipped step
   1 of your skill" and read as disobedience. In the view it is the record's
   fact, attributed to whoever withdrew it.
3. **Reasons and decisions are kept apart, with their own verbs.** A reason is
   "recorded by" someone "with" a tool. A decision is "approved by you". The
   harness appears only where a version was drafted or put on trial, never in
   the block that says who decided. For all three transcripts.
4. **The count comes with the withdrawal:** "1 of 2 reasons was withdrawn", and
   the reasons that still stand are named. A version isn't called groundless
   while a reason stands. For transcript 3, and its warning about false alarms.
5. **Nothing is recommended.** What replaced a reason is shown; what to do about
   it is not.
6. **Each choice says what it does.** "Not now" says that nothing changes and the
   report continues. Keeping a stale version says that it is still reported
   while it rests on a withdrawn reason (SPEC-FEEDBACK #42).
7. **What wasn't checked is said.** "1 reason couldn't be checked", and
   `drawn_from` is marked "not looked up". An empty withdrawal block never stands
   in for "couldn't look".
8. **Recorded text is quoted, never rendered.** Claim text and reasons pass
   through `practice.Visible`, and the view puts the message in text nodes only.

The sketches for the three cases are in `sketches.md`. The message departs from them
in three places:
- They say that making v2 standing means "v1 stops being your practice". Under
  technes/0.1 superseding passes nothing on: v1 keeps its own `standing`, only the
  newest standing version is in use, and `stale` goes on reporting v1 until the
  person retires it. The message says that.
- The tables sketch ends by saying that a version without the withdrawn reason
  stops the report. That is advice, and for the same reason not quite true, so it is
  left out (rule 5).
- They leave out the instructions of a first version. `decide` has to show them, so
  the message has them.

### 6. Choices, and Not now

The view offers the answers `decide` takes, as buttons, and **Not now**. The
version's present standing is labelled as keeping it, such as **Keep v1
standing**, which writes a second act as `decide` does. No button has focus when the view opens, so
a stray key presses nothing. One click writes: the person has read the message,
and the click is as much their act as typing the standing at the terminal.

### 7. The diff is folded, the withdrawal pinned

When the version supersedes one the person decided about, the message carries
the diff of its files, as `decide` does. In the view, the withdrawal and the
question stay at the top. The diff is below them and folded after 20 lines, but
the message digest covers all of it, so what was signed is what could be read.

### 8. Shared, not copied, inside technes-cli

The message builder and the act's check move from `internal/cli/decide.go` to
`internal/practice`, and both paths call them. The capability check, the signed
state, the `tools/list` filter and the view's postMessage code are copied from
intentions-cli with origin headers, as the family copies code.

## Risks / Trade-offs

- **A host that doesn't keep app-only tools from the model.** → Hidden per
  session for clients that don't declare the extension, `--no-ask`, and a
  checked-clients table in the README to recheck on each Desktop release. If a
  model could call both app-only tools, it could decide, and the tools would
  have to be switched off for that host.
- **The model calls `decide_ask` unprompted.** It can only put the question in
  front of the person. The tool description says to call it only when the person
  asks to decide, never because they sound sure.
- **A long message.** A diff can make the message long, and a long message is
  skimmed. → The withdrawal and question are pinned above the diff.
- **A rubber stamp.** A button is quicker than typing `standing`. → The message
  comes first and the buttons last, no button is focused, and each says what it
  does. Whether that is enough is a question for a repeat of the trial.
- **A claim retracted while the view is open.** → The message is rebuilt at
  answer time and the answer refused if it differs. The view then says to look
  again.

## Open Questions

- **Does `ui/update-model-context` reach the model in Desktop?** Settled: in Desktop
  19.39161.7 the model knew the person's answer. The fallback is still `show`.
- **Should the act record that it came from a view?** Nothing in the format has
  a place for it, as SPEC-FEEDBACK #43 found for a harness acting on request.
- **A repeat of the trial** with the view, in place of D+'s report in the system
  prompt, would test the rules in decision 5.
