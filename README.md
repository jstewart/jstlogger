# jstlogger

A terminal-based amateur radio logbook for recording QSOs (contacts), written
in Go with the [Charm](https://charm.land) TUI toolkit.

Created by Jason Stewart - K8JST

**Documentation: <https://jstewart.github.io/jstlogger/>**

> **Status:** early development. The app has a full-screen layout (header,
> body, help footer), global keybindings and rig control through Hamlib's
> rigctld. QSOs can be imported and exported as ADIF from the command
> line. QSO entry and logging in the app are not implemented yet.

## Features

- A mutt-style QSO index, with patterns to limit, sort and mark QSOs, and a
  pager for reading each one
- Entering QSOs one at a time, or a batch at once as Fast Log Entry text
- Rig control through Hamlib's rigctld
- Callbook lookup on QRZ.com and HamQTH
- Logging from WSJT-X, JTDX and MSHV, with worked-before highlighting
- LoTW sync without TQSL, and LoTW and eQSL AG status for every call
- ADIF import and export

## Install

Download a prebuilt binary for macOS, Linux or Windows from the
[releases page](https://github.com/jstewart/jstlogger/releases), or, with
Go 1.27.4 installed:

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
