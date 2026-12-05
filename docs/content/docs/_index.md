---
title: Welcome
weight: 1
---

A terminal-based amateur radio logbook for recording QSOs (contacts), written
in Go with the [Charm](https://charm.land) TUI toolkit.

Created by Jason Stewart - K8JST

> **Status:** early development. The app has a full-screen layout (header,
> body, help footer), global keybindings and rig control through Hamlib's
> rigctld. QSOs can be imported and exported as ADIF from the command
> line. QSO entry and logging in the app are not implemented yet.

## Features

- A [QSO index]({{< relref "/docs/using/qso-index.md" >}}) in the style of
  mutt, with [patterns]({{< relref "/docs/using/patterns.md" >}}) to limit,
  sort and mark QSOs, a [configurable layout]({{< relref "/docs/using/index-format.md" >}})
  and a [pager]({{< relref "/docs/using/showing-a-qso.md" >}}) for reading
  each QSO
- [Entering QSOs]({{< relref "/docs/using/new-qso.md" >}}) one at a time, or
  a batch at once as [Fast Log Entry]({{< relref "/docs/using/fast-log-entry.md" >}})
  text in your editor
- [Rig control]({{< relref "/docs/integrations/rig-control.md" >}}) through
  Hamlib's rigctld
- [Callbook lookup]({{< relref "/docs/integrations/callbook.md" >}}) on
  QRZ.com and HamQTH
- [Logging from WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}}), JTDX
  and MSHV, with worked-before highlighting
- [LoTW sync]({{< relref "/docs/integrations/lotw-eqsl.md" >}}) without TQSL,
  and LoTW and eQSL AG status for every call
- [ADIF import and export]({{< relref "/docs/integrations/adif.md" >}})
- A SQLite [logbook]({{< relref "/docs/using/logbook.md" >}}) that is backed
  up before every schema upgrade

## Where to next

New to jstlogger? Start with
[Download a release]({{< relref "/docs/getting-started/download.md" >}}),
then run it once to create its
[config file]({{< relref "/docs/getting-started/config-file.md" >}}). Press
`?` in any screen to see its keys, or read
[Keybindings and help]({{< relref "/docs/using/keybindings.md" >}}).

## Planned Features

Some of the features that I envision for jstlogger. These are the ones that are immediately useful to me. Feel free to open a pull request with your ideas.

### Offline Features

- A [mutt-like](http://www.mutt.org/) interface for logging QSOs

### Online Features

- Receive UDP messages from other apps (WSJTX, GridTracker, etc)
