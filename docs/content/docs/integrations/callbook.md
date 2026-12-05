---
title: Callbook lookup
weight: 2
---

jstlogger can look up a callsign in an online callbook,
[QRZ.com](https://www.qrz.com/) or [HamQTH](https://www.hamqth.com/), to
find the operator's name, QTH, grid, state, county and email. Configure
the services in the `[callbook]` section of the config:

```toml
[callbook]
# Services to try, in order, until one finds the call. Empty disables lookups.
services = ["qrz", "hamqth"]
cache_ttl = "168h"     # how long to keep a found call; "0" keeps it for the session only

[callbook.qrz]
username = "W1AW"
password = "..."
full_name = false      # true adds the last name to the first name

[callbook.hamqth]
username = "w1aw"
password = "..."
```

Any QRZ.com account can log in, but without an XML data subscription QRZ
returns limited data, mainly the name and basic address, and allows only a
few lookups a day. HamQTH is free with an account. For a portable call
such as `VE3/W1AW` or `W1AW/P`, jstlogger looks up the base call and keeps
the name, but not the grid or location, which may not apply where the
station is operating.

On the New QSO screen, once you pause typing the call (or leave the field),
jstlogger looks it up in the background and fills in Name, QTH, Grid,
State, County (as `ST,County`, the ADIF form, when the callbook gives both)
and Email. Typing never waits for the lookup. A value you typed is never
overwritten; changing the call replaces the values that were filled in,
and a call the callbook doesn't list clears them. The lookup is canceled
when the call changes, the QSO is saved or the screen closes, and an edited
QSO is never looked up.

Next to the call, the screen shows where the details came from: `QRZ.com`,
`QRZ.com (limited)` for a QRZ.com account without an XML subscription,
`HamQTH` or `logbook`. When no callbook is configured, or the lookup fails,
the details come from your latest earlier QSO with the same base call: the
name and email always, and the QTH, grid, state and county only when that
QSO was with exactly the same call. A failure also shows why: `callbook
login failed`, `lookup limit reached`, `callbook unreachable` or `lookup
failed`. A failed lookup never stops you saving the QSO.

To fill in QSOs logged offline or imported, mark them and press `;c`.
After a y/N question, jstlogger looks each marked QSO up in the callbook
alone, never in the logbook, and fills in its empty fields, as the New QSO
screen does; a value the QSO already has is never overwritten. It looks
up one QSO at a time, showing its progress on the status line, such as
`Looking up 37/120… esc to stop`, and `esc` stops it. It stops by itself
when the callbook is unreachable, the login fails or the lookup limit is
reached, since every QSO left would fail the same way. The status line
then sums it up, such as `84 updated, 12 unchanged, 3 not found, stopped:
callbook unreachable`. The QSOs it updated or found unchanged are
unmarked; the rest stay marked, so pressing `;c` again retries them. `;c`
is only available when a callbook is configured.

A QSO saved from the New QSO screen or [FLE]({{< relref "/docs/using/fast-log-entry.md" >}}), or
received by a listener, while the callbook is unreachable, or too slow to
answer, is tagged `callbook-pending`. Back online, mark them with `T ~y callbook-pending`
and press `;c`: each QSO the callbook finds loses the tag, and the rest
keep it for next time.

The passwords live in the config file, so keep it private (see
[Config file]({{< relref "/docs/getting-started/config-file.md" >}})). To keep the passwords out of the file, set
`JSTLOGGER_QRZ_PASSWORD` and `JSTLOGGER_HAMQTH_PASSWORD` instead; they
override the file. `--print-config` masks the passwords.
