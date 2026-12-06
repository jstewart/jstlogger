---
title: Troubleshooting
weight: 7
---

## Common problems

| Problem                                         | Try                                                       |
| ----------------------------------------------- | --------------------------------------------------------- |
| jstlogger won't start and mentions the config   | Run `jstlogger --check-config` to see what's wrong        |
| Colors are hard to read                         | Set your [background]({{< relref "/docs/using/colors.md" >}}) in the config |
| The rig shows a red `○`                         | Press `r` to see why it's disconnected; check `rigctld` is running ([Rig control]({{< relref "/docs/integrations/rig-control.md" >}})) |
| QSOs from WSJT-X don't appear                   | Check the address and port match in both programs ([Logging from WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}})) |
| WSJT-X QSOs reach GridTracker2 (or another program) but not jstlogger, or the other way round | Use a multicast address so every program gets them ([Sharing WSJT-X with other programs]({{< relref "/docs/integrations/wsjtx.md#sharing-wsjt-x-with-other-programs" >}})) |
| Callbook says `callbook login failed`           | Check your username and password ([Callbook lookup]({{< relref "/docs/integrations/callbook.md#when-the-lookup-fails" >}})) |
| LoTW skips QSOs with "no certificate"           | Check your `.p12` file is in place ([LoTW and eQSL]({{< relref "/docs/integrations/lotw-eqsl.md#why-a-qso-is-skipped" >}})) |
| `alt` keys don't work on macOS                  | Set your terminal to send Option as Meta ([Entering a QSO]({{< relref "/docs/using/new-qso.md#the-tabs" >}})) |
| Can't select text with the mouse                | Hold `Shift` (or `Option` in iTerm2) while dragging ([Mouse]({{< relref "/docs/using/mouse.md#selecting-text" >}})) |

## Debug log

When something isn't working and you can't tell why, the debug log
usually can. Start jstlogger with:

```sh
jstlogger --debug
```

and, in another terminal, watch the log as you use the app:

```sh
tail -f ~/.local/state/jstlogger/debug.log
```

(or `$XDG_STATE_HOME/jstlogger/debug.log` if you set that variable). On
Windows it's `C:\Users\<you>\.local\state\jstlogger\debug.log`. It
records rig activity, the background LoTW, eQSL and country file
downloads, and every QSO and error from WSJT-X.

{{< callout type="warning" >}}
The log can contain callsigns and responses from online services. Remove
anything private before you share it.
{{< /callout >}}

## Reporting a bug

Open a [bug report](https://github.com/jstewart/jstlogger/issues/new/choose)
and include:

- your operating system and terminal,
- the output of `jstlogger --version`,
- the steps that cause the problem, and
- if it helps, the relevant part of the debug log.

Remove passwords from anything you paste.
