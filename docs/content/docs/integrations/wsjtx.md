---
title: Logging from WSJT-X
weight: 3
---

jstlogger can listen for the QSOs you log in WSJT-X and add them to the
logbook as they arrive, the way GridTracker2 does. JTDX and MSHV speak the
same protocol and work the same way. Add a listener to the config file:

```toml
[listeners.wsjtx]
protocol  = "wsjtx"            # only "wsjtx" for now
address   = "224.0.0.1:2237"   # loopback or multicast ip:port; default "127.0.0.1:2237"
interface = "lo0"              # optional, multicast only: the interface to join on
tags      = ["wsjtx"]          # optional, added to each logged QSO
```

When you press **OK** in WSJT-X's Log QSO window, WSJT-X sends the QSO
as ADIF. jstlogger stores it, and the QSO index refreshes, keeping the
cursor where it was. A QSO WSJT-X sends again is skipped as a duplicate,
just as it would be on an ADIF import.

Before storing the QSO, jstlogger fills in what WSJT-X leaves out, just
as the New QSO screen does: the DXCC entity, continent and CQ and ITU
zones from the country file, the country from the DXCC code with the
name as ADIF lists it (such as `UNITED STATES OF AMERICA`), and the name,
QTH, grid, state, county and email from the [callbook]({{< relref "/docs/integrations/callbook.md" >}}),
or from your latest earlier QSO with the call when no callbook is
configured or the lookup fails. A value WSJT-X sent is kept, so the grid
it decoded wins over the callbook's, and a country it sent stays as it
was. If a lookup fails, the QSO is still stored with whatever was
found, and `--debug` logs the failure as a warning. jstlogger
doesn't fill in your station profile.

WSJT-X doesn't check what you type in the Log QSO window. If a field such
as **Pwr** or **RX Frequency** holds something jstlogger can't read (`10w`
and `1.5 kW` are fine), the QSO is still stored without that field, and
`--debug` logs a warning naming it. A QSO with an unreadable call, date or
time isn't stored.

The address must be a loopback or multicast address, never `0.0.0.0` or a
LAN address, and jstlogger ignores packets from other hosts, so nothing
else on your network can write to your log. Several listeners can run at
once, each in its own `[listeners.<name>]` table. If a listener can't
start (for example, the port is taken), jstlogger keeps running without
it; run with `--debug` to see why.

**Running alongside GridTracker2.** With a plain address such as
`127.0.0.1:2237`, only one program gets each packet, so jstlogger and
GridTracker2 can't both listen. Send to a multicast group instead, and
both receive every packet. On macOS, a group on the loopback interface
keeps the traffic on your machine:

1. In WSJT-X, open **Settings → Reporting**. Under **UDP Server**, set
   the address to `224.0.0.1` and the port to `2237`. In **Outgoing
   interfaces**, which appears once the address is a multicast group,
   choose `lo0` only. Set **Multicast TTL** to `1`.
2. In GridTracker2's settings, set its WSJT-X/JTDX UDP receive port to
   `2237`, turn on **Multicast**, and set the multicast IP to
   `224.0.0.1`.
3. Use the `[listeners.wsjtx]` table above, with `interface = "lo0"`.

This recipe has been tested on macOS only. On Linux, the loopback interface
is `lo`, which doesn't carry multicast by default (`ip link show lo` lacks
the `MULTICAST` flag), so it needs more setup there.

## Highlighting worked-before calls

A listener can also highlight the calls WSJT-X decodes in its Band
Activity window, by whether they're in your logbook, as GridTracker2
does. Turn it on with `highlight = true`:

```toml
[listeners.wsjtx]
protocol  = "wsjtx"
address   = "224.0.0.1:2237"
interface = "lo0"
highlight = true

[listeners.wsjtx.colors.worked]            # worked, but not on this band and mode
background = "#fff59d"

[listeners.wsjtx.colors.worked_band_mode]  # worked on this band and mode
foreground = "#9e9e9e"

[listeners.wsjtx.colors.new]               # never worked
background = ""
foreground = ""
```

Each color is `"#rrggbb"`, or `""` to keep WSJT-X's own. The colors
above are the defaults, which are filled in for any you leave out. New
calls aren't highlighted by default, since WSJT-X can mark them itself
(**Settings → Colors**).

For each decode, jstlogger picks the calling station (the call after
`CQ`, or the second call in a reply such as `W9XYZ K1ABC -10`) and looks
up its base callsign, so `K1ABC/P` counts as `K1ABC`. The band and mode
come from the dial frequency and mode WSJT-X reports, so a call isn't
marked as worked on this band and mode until WSJT-X has sent its status
once. When you log a QSO, the call's highlight updates on its next
decode. Lookups are cached for two minutes, so a busy band doesn't query
the logbook for every decode; a QSO you enter in jstlogger itself shows
in the highlights within that time.

The highlight is sent back to the WSJT-X that sent the decode, from the
listener's port. Highlighting is off unless you turn it on, so if
GridTracker2 already highlights calls for you, leave it off and the two
won't fight over the colors.
