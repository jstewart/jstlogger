---
title: Logging from WSJT-X
weight: 3
---

jstlogger can log your FT8 and other digital-mode QSOs automatically. When
you press **OK** in WSJT-X's Log QSO window, the QSO appears in your
jstlogger logbook straight away. JTDX and MSHV work the same way.

It can also color the calls WSJT-X decodes by whether you've
[worked them before](#highlighting-worked-before-calls), as GridTracker2
does.

## Setting up

{{% steps %}}

### Add a listener to your config

```toml
[listeners.wsjtx]
protocol = "wsjtx"
address  = "127.0.0.1:2237"
tags     = ["wsjtx"]   # optional: tags added to each logged QSO
```

### Point WSJT-X at it

In WSJT-X, open **Settings → Reporting**. Under **UDP Server**, set the
address to `127.0.0.1` and the port to `2237`.

### Restart jstlogger and log a QSO

The QSO shows up in the index as soon as you press **OK** in WSJT-X.

{{% /steps %}}

{{< callout type="info" >}}
Using GridTracker2 too? Only one program can listen on a plain address
like `127.0.0.1:2237`. See
[Running alongside GridTracker2](#running-alongside-gridtracker2).
{{< /callout >}}

## What gets logged

jstlogger fills in what WSJT-X leaves out, just like the
[New QSO screen]({{< relref "/docs/using/new-qso.md" >}}):

- The country, continent and zones, from the call.
- The name, QTH, grid, state, county and email, from your
  [callbook]({{< relref "/docs/integrations/callbook.md" >}}) or your last
  QSO with the station.

Anything WSJT-X sent is kept, so the grid it decoded wins over the
callbook's. If WSJT-X sends the same QSO twice, the second copy is
skipped.

If a field in the Log QSO window can't be read, such as a mistyped power,
the QSO is still logged without that field. A QSO with an unreadable call,
date or time isn't logged. Run with `--debug` to see why in the
[debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}}).

## Highlighting worked-before calls

jstlogger can color the calls in WSJT-X's **Band Activity** window, so you
can spot new ones at a glance. Turn it on in your listener:

```toml
[listeners.wsjtx]
protocol  = "wsjtx"
address   = "127.0.0.1:2237"
highlight = true
```

| Call is…                         | Default look              |
| -------------------------------- | ------------------------- |
| Worked, but not on this band and mode | Yellow background    |
| Worked on this band and mode     | Grey text                 |
| Never worked                     | Not highlighted (WSJT-X can mark these itself under **Settings → Colors**) |

To change the colors, use `"#rrggbb"`, or `""` to keep WSJT-X's own:

```toml
[listeners.wsjtx.colors.worked]            # worked, but not on this band and mode
background = "#fff59d"

[listeners.wsjtx.colors.worked_band_mode]  # worked on this band and mode
foreground = "#9e9e9e"

[listeners.wsjtx.colors.new]               # never worked
background = ""
foreground = ""
```

Good to know:

- A call isn't shown as worked on this band and mode until WSJT-X has
  reported its frequency and mode once.
- A QSO you just logged changes the call's color the next time it's
  decoded, within about two minutes.
- Portable calls count as the home call, so `K1ABC/P` counts as `K1ABC`.
- If GridTracker2 already highlights calls for you, leave this off so the
  two don't fight over the colors.

## Running alongside GridTracker2

To have WSJT-X send to both jstlogger and GridTracker2, use a multicast
address. On macOS, this keeps the traffic on your own computer:

{{% steps %}}

### WSJT-X

Open **Settings → Reporting**. Under **UDP Server**, set the address to
`224.0.0.1` and the port to `2237`. In **Outgoing interfaces**, choose
`lo0` only, and set **Multicast TTL** to `1`.

### GridTracker2

In its settings, set the WSJT-X/JTDX UDP receive port to `2237`, turn on
**Multicast**, and set the multicast IP to `224.0.0.1`.

### jstlogger

```toml
[listeners.wsjtx]
protocol  = "wsjtx"
address   = "224.0.0.1:2237"
interface = "lo0"
```

{{% /steps %}}

{{< callout type="warning" >}}
This recipe has been tested on macOS only. On Linux, the loopback
interface (`lo`) doesn't carry multicast without extra setup.
{{< /callout >}}

## Security

The listener only accepts a loopback or multicast address, never
`0.0.0.0` or a LAN address, and ignores packets from other computers, so
nothing else on your network can write to your log.

You can run several listeners at once, each in its own
`[listeners.<name>]` section. If one can't start, for example because the
port is in use, jstlogger keeps running without it; run with `--debug` to
see why.
