# Contributing to jstlogger

Thanks for your interest in jstlogger. Bug reports, feature ideas and pull
requests are all welcome.

## Reporting bugs

Open a [bug report](https://github.com/jstewart/jstlogger/issues/new/choose).
It asks for your OS, terminal, `jstlogger --version`, the steps to
reproduce the problem and, if it helps, the relevant part of the
[debug log](https://jstewart.github.io/jstlogger/docs/troubleshooting/#debug-log).
Remove passwords and other credentials from anything you paste.

Report security problems privately instead; see [SECURITY.md](SECURITY.md).

## Proposing features

Open a [feature request](https://github.com/jstewart/jstlogger/issues/new/choose)
before you start on anything large, so we can agree on the approach first.
Describe the problem you want solved and how you'd use the feature on the
air, not only the change you have in mind.

## Building

You need Go 1.27.5 (pinned in `go.mod` and `.tool-versions`) and,
optionally, [just](https://github.com/casey/just) to run the project
recipes. See
[Building from source](https://jstewart.github.io/jstlogger/docs/getting-started/building/)
in the docs.

## Development

The `justfile` has a recipe for each common task:

```sh
just build     # build ./jstlogger (optimizations disabled, for debugging)
just run       # build, then launch the app
just test      # go test ./... -short
just format    # gofmt -w .
just lint      # golangci-lint run
just vuln      # govulncheck ./...
just vendor    # go mod tidy && go mod vendor
just generate  # go generate ./... (regenerates mocks)
just release-check  # check the GoReleaser config and build a snapshot into dist/
just docs      # preview the docs site at http://localhost:1313/jstlogger/
just tools     # install the golangci-lint, govulncheck and GoReleaser versions CI uses
just --list    # list all recipes
```

`just lint`, `just vuln` and `just release-check` need golangci-lint,
govulncheck and GoReleaser. Run `just tools` once to install the versions
CI uses into `$GOBIN`. They are installed with `go install`, not added to
`go.mod`. CI runs lint and vulncheck on every pull request and push to
main, and fails when either finds a problem. The linters are configured in
`.golangci.yml`; a `//nolint` must name the linter and say why.

Before you open a pull request:

- Run `just format`, `just lint` and `just test`. CI runs the linters and
  govulncheck on every pull request and fails if either finds a problem.
  It runs the tests on Linux and Windows. macOS tests run once a change is
  on main, so if you're not on a Mac, watch for a failure there after
  merging.
- Add or update tests for what you changed. Tests use testify's `assert`
  and `require`, and mocks generated with `mockgen`.
- Don't add a dependency without asking first; prefer the standard library.
- Update the docs, the Markdown pages under `docs/content/`, when you
  change something a user can see. `just docs` previews them.

[AGENTS.md](AGENTS.md) describes the coding conventions in more detail.

To check that one of your own ADIF files survives an import and export,
point the round-trip test at it:

```sh
JSTLOGGER_ROUNDTRIP_ADIF=/path/to/log.adi go test -run TestRoundTripExternalFile .
```

## Project layout

```
main.go            entry point; parses flags, loads config and starts the app
docs/              the documentation site (Hugo + Hextra), published to GitHub Pages
internal/adif/     ADIF .adi file reading, writing and comparison
internal/callbook/ QRZ.com and HamQTH callbook lookups, with caching
internal/callinfo/ what is known about a call: DXCC entity and callbook details
internal/config/   config file loading, validation and session overrides
internal/dxcc/     DXCC entity lookup from callsign prefixes (AD1C Big CTY)
internal/eqsl/     eQSL AG member list download, storage and lookup
internal/feed/     conditional download and sync metadata shared by the lists
internal/highlight/ which decoded calls to highlight in WSJT-X, and in what colors
internal/indexfmt/ QSO index format parsing and column values
internal/listener/ UDP listeners for other programs (WSJT-X): logged QSOs, decodes, replies
internal/logbook/  QSO storage: SQLite store, filtering, paging and tags
internal/lotw/     LoTW user activity feed download, storage and recency
internal/rig/      rigctld client: polls the rig and sends it commands
internal/tui/      Bubble Tea models, keybindings and styles for the UI
migrations/        SQL schema migrations, embedded and applied at startup
testdata/          synthetic ADIF files for the import/export tests
```

## Dependencies

Direct dependencies (see `go.mod`):

| Module                                                   | Purpose                                                        |
| -------------------------------------------------------- | -------------------------------------------------------------- |
| [`charm.land/bubbletea/v2`](https://charm.land/bubbletea) | TUI framework (Elm-style model / update / view)                |
| [`charm.land/bubbles/v2`](https://charm.land/bubbles)     | Ready-made TUI components (keybindings, help footer, text input) |
| [`charm.land/lipgloss/v2`](https://charm.land/lipgloss)   | Terminal styling and layout                                    |
| [`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite)  | Pure-Go SQLite driver for the logbook (no cgo)                 |
| [`github.com/stretchr/testify`](https://github.com/stretchr/testify) | Test assertions (`assert`, `require`); tests only   |
| [`go.uber.org/mock`](https://github.com/uber-go/mock)     | `mockgen` and the gomock runtime for generated mocks; tests only |

Everything else in `go.mod` is an indirect dependency pulled in by these.

## Releasing

Pushing a version tag (SemVer with a `v` prefix, such as `v0.1.0`) runs the
CI checks and, if they pass, builds the binaries with GoReleaser
(`.goreleaser.yaml`) and publishes them as a GitHub Release, with a
changelog grouped from the conventional-commit messages since the last
tag:

First point the Claude Code plugin at the new release. Its marketplace
fetches the plugin from the release tag, so users get the skills written
for the tools in that release, and they only get an update when the
plugin's version changes. Run `just plugin-version 0.1.0` (no `v`), and
merge the change to `main`. The release fails if the plugin's version and
the tag don't match.

Then tag the merged commit:

```sh
git checkout main && git pull
just format && just lint && just test && just vuln
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

Then check the release notes on GitHub, and that a downloaded binary's
`--version` reports the new version. `just release-check` builds the same
archives locally without publishing anything.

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
