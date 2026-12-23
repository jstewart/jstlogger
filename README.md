# jstlogger

A terminal-based amateur radio logbook for recording QSOs (contacts), written
in Go with the [Charm](https://charm.land) TUI toolkit.

Created by Jason Stewart - K8JST

**Documentation: <https://jstewart.github.io/jstlogger/>**

![The jstlogger QSO index, listing FT8 QSOs with their date, call, reports, band, distance, country and tags](docs/static/images/screenshot.png)

## Features

- A mutt-style QSO index, with patterns to limit, sort and mark QSOs, and a
  pager for reading each one
- Entering QSOs one at a time, or a batch at once as Fast Log Entry text
- Rig control through Hamlib's rigctld
- Callbook lookup on QRZ.com and HamQTH
- Logging from WSJT-X, JTDX and MSHV, with worked-before highlighting
- LoTW sync without TQSL, and LoTW and eQSL AG status for every call
- ADIF import and export
- An MCP server, so AI agents such as Claude can answer questions about
  your log, and a Claude Code plugin that sets it up. It's read-only unless
  you let the agent log, edit and tag QSOs too

## Install

Download a prebuilt binary for macOS, Linux or Windows from the
[releases page](https://github.com/jstewart/jstlogger/releases), or, with
Go 1.27.5 installed:

```sh
go install github.com/jstewart/jstlogger@latest
```

Then run `jstlogger`. On the first run it writes a commented config file to
`~/.config/jstlogger/config.toml`.

See [Getting started](https://jstewart.github.io/jstlogger/docs/getting-started/)
for checksums, macOS Gatekeeper and building from source.

## Contributing

Pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to
report bugs, propose features and prepare a pull request, including the
rules for AI-assisted pull requests. Report security problems privately, as
described in [SECURITY.md](SECURITY.md).

## License

jstlogger is released under the MIT License. See [LICENSE](LICENSE) for
the full text.

The DXCC country data is AD1C's
[Big CTY](https://www.country-files.com/big-cty/) file, distributed under
the terms in
[`internal/dxcc/cty-copyright.txt`](internal/dxcc/cty-copyright.txt).

Lists of bands, modes, DXCC entities and other values come from the
[ADIF specification](https://adif.org.uk/) by the ADIF Development Group.

jstlogger is built from open-source Go libraries under permissive
licenses such as MIT, BSD-3-Clause and Apache-2.0. Their license texts
are in [THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES), which ships in every
release archive alongside the Big CTY notice.
