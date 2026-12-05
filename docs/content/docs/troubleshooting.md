---
title: Troubleshooting
weight: 6
---

## Debug log

Run `jstlogger --debug` to log rig events (state changes, connection
changes and commands), the background LoTW, eQSL and DXCC syncs, and the
QSOs and errors of [UDP listeners]({{< relref "/docs/integrations/wsjtx.md" >}}) to
`$XDG_STATE_HOME/jstlogger/debug.log`
(`~/.local/state/jstlogger/debug.log` by default). Watch it with
`tail -f` in another terminal.

The log can include callsigns, hosts and service responses, so jstlogger
creates it with mode `0600`, in a directory with mode `0700`. An existing
log keeps its mode; run `chmod 600` on it to make it private.

## Checking the config

`jstlogger --check-config` validates the config file and reports every
problem it finds, then exits. `--print-config` prints the config jstlogger
actually uses, after defaults and session options are applied, with the
passwords masked. See the
[Configuration reference]({{< relref "/docs/configuration.md" >}}).

## Reporting a bug

Open a [bug report](https://github.com/jstewart/jstlogger/issues/new/choose)
with your OS, terminal, `jstlogger --version`, the steps to reproduce the
problem and, if it helps, the relevant part of the debug log. Remove
passwords and other credentials from anything you paste.
