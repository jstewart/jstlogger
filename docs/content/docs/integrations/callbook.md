---
title: Callbook lookup
weight: 2
---

jstlogger can look up the station you're working on
[QRZ.com](https://www.qrz.com/) or [HamQTH](https://www.hamqth.com/) and
fill in their **name, QTH, grid, state, county and email** for you.

## Setting up

Add your accounts to the config. jstlogger tries the services in the order
you list them until one finds the call:

```toml
[callbook]
services = ["qrz", "hamqth"]

[callbook.qrz]
username = "W1AW"
password = "..."

[callbook.hamqth]
username = "w1aw"
password = "..."
```

{{< callout type="info" >}}
**Which service?** HamQTH is free with an account. Any QRZ.com account
works, but without an XML Data subscription QRZ.com only gives the name
and basic address, and only a few lookups a day.
{{< /callout >}}

To keep your passwords out of the config, set
`JSTLOGGER_QRZ_PASSWORD` and `JSTLOGGER_HAMQTH_PASSWORD` instead.

## Looking up as you log

On the [New QSO screen]({{< relref "/docs/using/new-qso.md" >}}), type the
call and pause. jstlogger looks it up in the background and fills in the
details; you never have to wait for it.

- **What you type wins.** A field you've typed in is never overwritten.
- **Changing the call** replaces what was filled in.
- **Portable calls** such as `VE3/W1AW` or `W1AW/P` are looked up by the
  home call. The name is filled in, but not the grid or location, since the
  station is somewhere else.

Next to the call, the screen shows where the details came from:

| Label                | Means                                                  |
| -------------------- | ------------------------------------------------------ |
| `QRZ.com`            | Found on QRZ.com                                       |
| `QRZ.com (limited)`  | Found on QRZ.com, with an account that has no XML subscription |
| `HamQTH`             | Found on HamQTH                                        |
| `logbook`            | Copied from your last QSO with the station             |

### When the lookup fails

If no callbook is set up, or a lookup fails, jstlogger fills in what it
can from your last QSO with the station instead. A failed lookup never
stops you saving the QSO. The screen shows why it failed:

| Message                 | What to do                                     |
| ----------------------- | ---------------------------------------------- |
| `callbook login failed` | Check your username and password               |
| `lookup limit reached`  | Wait, or use a subscription or another service |
| `callbook unreachable`  | Check your internet connection                 |
| `lookup failed`         | Check the [debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}}) |

## Filling in QSOs later

QSOs you imported, or logged while offline, can be filled in from the
callbook in one go:

{{% steps %}}

### Mark the QSOs

In the [index]({{< relref "/docs/using/qso-index.md#marking-qsos" >}}),
mark them with `t`, or mark by pattern with `T`.

### Press `;c` and confirm

jstlogger looks each QSO up and fills in its empty fields. Anything a QSO
already has is left alone. The status line shows the progress, and `esc`
stops it.

### Check the summary

When it's done, the status line sums up, such as
`84 updated, 12 unchanged, 3 not found`. The QSOs that were dealt with are
unmarked; the rest stay marked, so you can press `;c` again to retry them.

{{% /steps %}}

### Logging while offline

If the callbook can't be reached when you save a QSO, from the New QSO
screen, [Fast Log Entry]({{< relref "/docs/using/fast-log-entry.md" >}}) or
[WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}}), the QSO is tagged
`callbook-pending`. When you're back online, catch up with:

1. `T` then `~y callbook-pending` to mark them all.
2. `;c` to look them up.

Each QSO the callbook finds loses the tag.

## Other settings

```toml
[callbook]
cache_ttl = "168h"     # how long to remember a found call; "0" for this session only

[callbook.qrz]
full_name = true       # add the last name to the first name
```
