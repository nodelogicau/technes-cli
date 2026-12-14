# technes

A command-line tool for [technes](https://github.com/nodelogicau/technes), a
profile of Agent Skills for procedural memory that keeps its reasons.

It is a sibling of [`particulars`](https://github.com/nodelogicau/particulars-cli),
[`intentions`](https://github.com/nodelogicau/intentions-cli) and
[`episodes`](https://github.com/nodelogicau/episodes-cli), and implements
`technes/0.1`.

> **Only `validate` exists so far.** Writing skills, deciding about them,
> reporting the ones whose reasons were withdrawn, and serving them over MCP are
> planned in
> [`bootstrap-technes-cli`](openspec/changes/bootstrap-technes-cli/proposal.md).

## Use

```
go install ./cmd/technes
technes validate [path] [--json]
```

The path is a skill's directory or a workspace. [docs/validator.md](docs/validator.md)
has the exit codes, the JSON report and what isn't checked.

## Where it came from

The validator was built in the technes repository, from the draft profile and the
Agent Skills specification alone, as the condition for declaring `technes/0.1`.
Its history is kept here. [docs/validator.md](docs/validator.md#what-was-read) says
what its builder read, and [SPEC-FEEDBACK.md](SPEC-FEEDBACK.md) lists the 41
questions it raised.

The technes README decides what the profile requires, not this tool.

## Development

`make test`, `make lint` and `make cross`. The tests use a copy of the declared
README and specs in `internal/validate/testdata/profile`, which came from technes
under CC0.

## License

[MIT](LICENSE).
