# Contributing to jstlogger

Thanks for your interest in jstlogger. Bug reports, feature ideas and pull
requests are all welcome.

## Reporting bugs

Open a [bug report](https://github.com/jstewart/jstlogger/issues/new/choose).
It asks for your OS, terminal, `jstlogger --version`, the steps to
reproduce the problem and, if it helps, the relevant part of the
[debug log](README.md#debug-log). Remove passwords and other credentials
from anything you paste.

Report security problems privately instead; see [SECURITY.md](SECURITY.md).

## Proposing features

Open a [feature request](https://github.com/jstewart/jstlogger/issues/new/choose)
before you start on anything large, so we can agree on the approach first.
Describe the problem you want solved and how you'd use the feature on the
air, not only the change you have in mind. The
[Planned Features](README.md#planned-features) list has ideas.

## Building

You need Go 1.27.4 (pinned in `go.mod` and `.tool-versions`) and,
optionally, [just](https://github.com/casey/just) to run the project
recipes. See [Building and running](README.md#building-and-running) in the
README.

## Development

The `justfile` has a recipe for each common task:

```sh
just build     # build ./jstlogger (optimizations disabled, for debugging)
just run       # build, then launch the app
just test      # go test ./... -short
just format    # gofmt -w .
just lint      # golangci-lint run
just vuln      # govulncheck ./...
just generate  # go generate ./... (regenerates mocks)
just tools     # install the golangci-lint and govulncheck versions CI uses
just --list    # list all recipes
```

Run `just tools` once before using `just lint` or `just vuln`.

Before you open a pull request:

- Run `just format`, `just lint` and `just test`. CI runs the linters and
  govulncheck on every pull request and fails if either finds a problem.
- Add or update tests for what you changed. Tests use testify's `assert`
  and `require`, and mocks generated with `mockgen`.
- Don't add a dependency without asking first; prefer the standard library.
- Update the README when you change something a user can see.

[AGENTS.md](AGENTS.md) describes the project layout and coding conventions
in more detail.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/), for
example `feat: add a band filter to the QSO index` or
`fix: keep the cursor on the selected QSO after a sync`. Keep each commit to
one logical change, and work on a branch rather than `main`.

## AI-assisted pull requests

You're welcome to use AI tools to write code for jstlogger, but every pull
request must have a human behind it. Pull requests with no sign of human
involvement will be rejected.

- **A person must review it first.** Before you open a pull request, read
  and understand every change in it. You're responsible for the code, not
  the tool that wrote it.
- **Summarize it in plain language.** The description should explain what
  changed and why, the way you'd explain it to another ham. Leave out
  needless technical jargon.
- **Let the code speak for itself.** Don't list files, functions or line
  numbers in the description, or paste in code. The diff already shows
  them.
- **Be there for the review.** Answer questions and make changes yourself.
  Pull requests that are opened and left alone, or that get only automated
  replies, will be closed.

## License

By contributing, you agree that your contributions are released under the
[MIT License](LICENSE).
