---
title: Welcome
weight: 1
---

jstlogger is an amateur radio logbook that runs in your terminal. It's
fast, works entirely from the keyboard, and will feel at home if you use
mutt or vim. It's written in Go with the [Charm](https://charm.land) TUI
toolkit.

Created by Jason Stewart - K8JST

![The jstlogger QSO index, listing FT8 QSOs with their date, call, reports, band, distance, country and tags](/images/screenshot.png)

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
- Questions about your log answered by
  [AI agents]({{< relref "/docs/integrations/ai-agents.md" >}}) such as
  Claude, if you set it up
- A SQLite [logbook]({{< relref "/docs/using/logbook.md" >}}) that is backed
  up before every schema upgrade

## Where to next

New to jstlogger? Start with
[Download a release]({{< relref "/docs/getting-started/download.md" >}}),
then run it once to create its
[config file]({{< relref "/docs/getting-started/config-file.md" >}}). Press
`?` in any screen to see its keys, or read
[Keybindings and help]({{< relref "/docs/using/keybindings.md" >}}).

Already set up? [Common workflows]({{< relref "/docs/workflows/_index.md" >}})
has recipes for switching stations, guest operating, POTA activations,
syncing selected QSOs with LoTW, finding your DX and exporting QSOs.
