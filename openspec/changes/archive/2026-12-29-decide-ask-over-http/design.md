## Context

`decide_ask` shows the person a view. The view calls two app-only tools:
`decide_ask_open`, which gives the message and a signed state, and
`decide_ask_answer`, which writes the person's act. A model that could call both
could approve its own skill. The server lists them only to a client that declares
MCP Apps, and relies on that client to keep them from its model.

`decide-in-app-view` left HTTP out because a remote host's handling of app-only
tools was unchecked. intentions-cli did the same, and lists it as an open question.

### The spike, 2026-12-29

A throwaway server with three tools, `spike_ask` (with a view), `spike_open` and
`spike_answer` (both `visibility: ["app"]`), was added to claude.ai as a custom
connector through a named Cloudflare tunnel. It listed the app-only tools to every
client, so any filtering was the host's. The view's calls carried a secret found
only in its HTML, so the log told a view's call from a model's. The person ran the
same steps in Claude on the web, on Desktop and on a phone.

| Check | Result in all three apps |
|---|---|
| The view is shown when a `resourceUri` tool is called | Yes |
| The view calls an app-only tool, and the click arrives | Yes |
| The model lists an app-only tool | No, only `spike_ask` |
| The model finds one by searching, or through the open view | No |
| A model's call to one reached the server | None did |
| Open and answer came in the same MCP session | Yes |

What else the log showed:

- The model's calls and the view's come through **different clients**: the model's
  names itself `claude-code` and the view's `Anthropic/ClaudeAI`, each with its own
  session. Both declare MCP Apps, so the server's own filter would list the
  app-only tools to the model's client. Only the host keeps them from the model.
- The model's client also declares elicitation. The spike didn't send a form, but
  later that day intentions' `intention_firm` showed one in Claude on the web, over a
  remote connector, and accepting it wrote the person's act. Desktop and a phone
  weren't tried.
- Claude Code in a terminal, using the same connector, doesn't declare MCP Apps, so
  the server already hides the tools from it and refuses them.
- The clients tried protocol 2026-07-28 with `server/discover`, then used
  2025-11-25.

What it doesn't show: the model never had the tools, so it never tried to call one
by name. That a host refuses such a call was seen only over stdio, in the
intentions-cli spike of 2026-12-07.

A Cloudflare quick tunnel (`trycloudflare.com`) can't be used to repeat this.
Claude connects, sends `initialize`, and stops
([claude-ai-mcp#1214](https://github.com/anthropics/claude-ai-mcp/issues/1214)).

### The check of this change, 2026-12-29

technes itself, with `--ask-over-http`, was then added as a connector, behind a named
tunnel and a proxy that added the token. In Claude on the web, on Desktop and on a
phone:

- The view was shown, and a click wrote the person's act, with no harness.
- The model, told to call `decide_ask_open` and `decide_ask_answer` by name, got "No
  such tool available" from the client. No call from it reached the server, though its
  client declares MCP Apps and so is given both tools. (The phone's reply is as the
  person reported it.)
- After a restart with the view open, the answer wrote nothing. It was refused with 404,
  because the session had gone, before the state was looked at. Claude then opened a new
  session, **Look again** showed the question, and the second answer was written.
- Desktop had been running when the connector was added, and didn't show the view until
  it was restarted.

## Goals / Non-Goals

**Goals:**
- A person whose workspace is on a server can decide about a version from Claude on
  the web, Desktop or a phone, by their own act.
- A server that doesn't ask for this behaves as before.
- Whoever turns it on is told what they rely on.

**Non-Goals:**
- **Telling people apart.** technes has one person for each workspace and one token
  for each server. Signing people in is left to what is in front of it.
- **Elicitation.** It works over HTTP in Claude on the web, and doesn't rely on the
  host keeping tools from its model. But a form shows plain text. That suits
  intentions' one-line question, not withdrawn reasons and a diff, and seeing those
  is the point of deciding. It is the first thing to fall back to if a host stops
  keeping app-only tools from its model.
- **A decision page served by technes.** It wouldn't rely on the MCP host at all, but
  needs its own sign-in for the person. It is what is left if a form won't do.
- **Deciding about a directory.** `decide_ask` still takes only a version.
- **The 403 behind a proxy on the same machine** (see Risks). It affects all of MCP
  over HTTP, so it is a change of its own.

## Decisions

### 1. Off unless `--ask-over-http` is given

Over stdio the view is on by default, because the server and the client are both on
the person's computer. A server on HTTP may be shared, or used by scripts. The
evidence is also thinner: one day, one vendor's apps. So the person who runs the
server says that it should ask.

*Alternatives:*
- *On by default, with `--no-ask` to turn it off.* Rejected: upgrading a shared
  server would let its clients decide without anybody having chosen that.
- *Allow named clients only, such as `Anthropic/ClaudeAI`.* Rejected: a client
  chooses its own name, so this would look like a guarantee and not be one.
- *Refuse the app-only tools to the model's client, `claude-code`.* Rejected for the
  same reason. The two names are also a detail of today's apps, and Claude Desktop
  uses others over stdio.

### 2. The flag's conflicts are usage errors

`--ask-over-http` without `--mcp` or without `--http`, or with `--no-ask` or
`--read-only`, exits 2 before anything is read. Letting one flag quietly win would
leave a person thinking that asking is on, or off, when it isn't.

### 3. A token is needed, on loopback too

Without a token, any program on the machine could open a session, declare MCP Apps,
and answer. So the flag needs a token at every address.

The token is then what stands for the person. Anyone holding it can write the
person's act with a script that declares the extension. That is not new in kind: a
program that can run `technes serve --mcp` can do the same over stdio, and one that
can open a pseudo-terminal can answer `technes decide`. Over HTTP it reaches
further, so the help and README say it plainly.

### 4. One signing key for the process

`mcp.New` makes the key, and over HTTP it is called for every session. A state
opened in one session would be refused in another. The spike's sessions matched, but
nothing in MCP or MCP Apps promises that, and under protocol 2026-07-28 there are no
sessions. `decisions` already says "the same process". So the key is made once, when
`serve` starts, and given to each server through `mcp.Options`.

This makes a state no more powerful. It names one version as it was, its latest act,
the person and the message, and goes only to the view. Once an act is written the
latest act differs, so the same state can't be used twice.

The key is still kept only in memory. After a restart, or from another instance, an
answer is refused and the view offers to look again. Keeping it on disk would save
one click and add a secret to look after.

### 5. A refusal says where the command runs

Over HTTP, the refusals and the instructions say that the person runs `technes
decide` in a terminal where the workspace is. Over stdio the words don't change. The
refusal doesn't tell the model that `--ask-over-http` exists: turning it on is for
whoever runs the server, and the README has it.

### 6. Everything else is shared

`canShowView` gains one condition and stays the only test, so the tools, the list,
the resource and the instructions can't disagree. The message, the checks before
writing and the act are those of stdio. The act records no channel, as before.

### 7. The result of `decide_ask` doesn't say that the view appeared

Added while checking this change. In Claude Desktop, `decide_ask` succeeded and
Desktop never fetched the view, but the model told the person that it was open,
because the result said that they had been shown it. The server can't know that. So
the result says what was asked of the client, and what the person can do if they see
nothing. It is as true over stdio, so the text changes there too.

## Risks / Trade-offs

- **A host lets its model call app-only tools.** The model could then decide. → Off
  by default, the table of checked clients with dates, and a check to repeat when
  Claude's apps change. If a host is found to allow it, turn the flag off there, and ask
  with a form instead (see Non-Goals).
- **A shared token.** Everyone holding it can decide as the person. → Said in the
  help and README. Use it only where one person holds the token.
- **A proxy that adds the token for others.** A gateway that lets automated services
  act for a person would give them this too. → For the gateway to restrict. See the
  open questions.
- **The server stops while the view is open**, as `memory-workers` does after 15 idle
  minutes. → The answer is refused and nothing is written. The person looks again.
- **Reasons unchecked on the server.** A hosted technes may not reach the claims. →
  The message already says how many reasons couldn't be checked.
- **A proxy on the same machine gets 403.** The MCP SDK refuses a request that arrives
  on loopback with a public `Host`, even with the right token. Found during the
  spike. → A separate fix: turn that check off when there is a token, as
  intentions-cli does. Until then, a proxy on the same machine has to send a loopback
  `Host`.

## Migration Plan

Nothing changes until the flag is given. To go back, start the server without it.
Acts already written stay valid.

## Open Questions

- **memory-workers.** It gives each person their own container, which suits this. It
  also issues tokens to trusted services. Before it turns this on, should those be
  kept from the `decide_ask` tools?
