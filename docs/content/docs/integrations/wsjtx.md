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

## One program or several?

WSJT-X sends its QSOs and decodes to a single UDP address. How you set it
up depends on how many programs need them:

- **Only jstlogger:** use a plain address such as `127.0.0.1:2237`, as in
  the steps below.
- **jstlogger and other programs**, such as GridTracker2 or another
  logger: you **need a multicast address**. With a plain address, only one
  program receives each packet, so the others miss QSOs. With a multicast
  address, every program listening gets every packet. See
  [Sharing WSJT-X with other programs](#sharing-wsjt-x-with-other-programs).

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

{{< callout type="warning" >}}
These steps are for jstlogger alone. If GridTracker2 or another program
also listens to WSJT-X, use
[multicast](#sharing-wsjt-x-with-other-programs) instead, or some QSOs
will reach only one of them.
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
| In a DXCC entity you've never worked (ATNO) | Pink background |
| In a DXCC entity you haven't worked on this band | Orange background |
| In a DXCC entity you haven't worked in this mode class (phone, CW or digital) | Cyan background |

The DXCC colors win over the others: a call in an entity new on this band is
orange even if you've worked the call before. The New QSO screen's
[worked-before panel]({{< relref "/docs/using/new-qso.md" >}}) explains
the mode classes.

To change the colors, use `"#rrggbb"`, or `""` to keep WSJT-X's own:

```toml
[listeners.wsjtx.colors.worked]            # worked, but not on this band and mode
background = "#fff59d"

[listeners.wsjtx.colors.worked_band_mode]  # worked on this band and mode
foreground = "#9e9e9e"

[listeners.wsjtx.colors.new]               # never worked
background = ""
foreground = ""

[listeners.wsjtx.colors.new_entity]        # DXCC entity never worked
background = "#f48fb1"

[listeners.wsjtx.colors.new_entity_band]   # DXCC entity not worked on this band
background = "#ffcc80"

[listeners.wsjtx.colors.new_entity_mode]   # DXCC entity not worked in this mode class
background = "#80deea"
```

To turn a DXCC color off, set both its `background` and `foreground` to
`""`; the call then gets its worked-before color instead.

Good to know:

- A call isn't shown as worked on this band and mode until WSJT-X has
  reported its frequency and mode once.
- A QSO you just logged changes the call's color the next time it's
  decoded, within about two minutes.
- Portable calls count as the home call, so `K1ABC/P` counts as `K1ABC`.
  The DXCC colors go by where the station is, though: `VE3/K1ABC` is in
  Canada.
- If GridTracker2 already highlights calls for you, leave this off so the
  two don't fight over the colors.

## Sharing WSJT-X with other programs

To log to jstlogger and another program at the same time, WSJT-X must send
to a **multicast** address, which every listening program receives. A
plain address like `127.0.0.1:2237` delivers each packet to only one
program, so QSOs go missing from the others.

Every program then listens on the same multicast address and port. Here's
the setup for jstlogger and GridTracker2; other programs that support
multicast are set up the same way. On macOS, this keeps the traffic on
your own computer:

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
