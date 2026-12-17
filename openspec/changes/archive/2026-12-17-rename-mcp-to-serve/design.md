## Context

`technes mcp [--trial]` starts an MCP server over standard input and output. It
serves the standing skills and offers the `staleness` and `show` tools. The verb
is in `internal/cli/mcp.go`, and the server itself is in `internal/mcp`.

The three sibling CLIs start their servers with
`serve [--mcp] [--api] [--http ADDR …]`. `serve` with neither `--mcp` nor
`--api` is a usage error ("serve needs --mcp or --api"). `--api` adds read-only
REST views and needs `--http`. technes has neither REST views nor HTTP.

v0.1.0 and v0.1.1 shipped on 2026-12-16 with `mcp`.

## Goals / Non-Goals

**Goals:**

- `technes serve --mcp` starts the same server that `technes mcp` does now.
- `technes serve` is refused in the same way that the siblings refuse it.

**Non-Goals:**

- `--api` and `--http`. The flag shape leaves room for them, but this change
  adds neither.
- Renaming `internal/mcp` or changing anything the server does.

## Decisions

**`--mcp` is required, not the default.** With only one thing to serve, a
default would be shorter. But if `serve` alone meant MCP, adding `--api` later
would either change what plain `serve` does or make technes the only one of the
family where `serve` alone works. Requiring the flag now costs one flag in a
client config that is written once. Refusing reads "serve needs --mcp", exit 2,
with the same error code as other usage errors.

**No alias for `mcp`.** A hidden alias would keep existing client configs
working, but it would be a second name that the skill test, the help and the
docs don't know about, and the siblings have no such verb. The verb was
published for a day, and the only known config is the README's example. An
unknown verb is already a clear usage error. The alternative, a deprecated
alias that prints a warning to standard error, would write to standard error
from a server whose client may show that output to the person as a failure.
A hidden `mcp` that serves nothing and only refuses, naming `serve --mcp`,
would say where the verb went. It was left out for the same reason as the
alias: it is a verb that nothing else documents, kept for a day's worth of
users.

**`serve` keeps `mcp`'s refusal of `--json`.** The existing `noJSON` check moves
with the verb, naming `serve`.

**`--trial` and `--claims` stay where they are.** They're flags of `serve`.
`--trial` without `--mcp` is still refused for the missing `--mcp`, because
there is nothing else for it to change.

## Risks / Trade-offs

- [A person's MCP client config still runs `technes mcp`, and the server fails
  to start after an upgrade] → The v0.2.0 release notes and README say
  "`technes mcp` is now `technes serve --mcp`". The error itself only says
  `unknown command "mcp" for "technes"` and exits 2, so the notes are what
  tell the person the new name.
- [`decide-in-app-view` is drafted against `technes mcp` and adds `--no-ask`]
  → Whichever change lands second updates the other's mentions. `--no-ask`
  becomes a flag of `serve`.

## Migration Plan

Release as v0.2.0. Anyone with a client configured for `technes mcp` changes
it to `technes serve --mcp`, keeping the other flags. Rolling back means
installing v0.1.1.
