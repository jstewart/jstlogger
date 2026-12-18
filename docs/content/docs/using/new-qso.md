---
title: Entering a QSO
weight: 6
---

Press `a` in the index to open the **New QSO** screen. Type the details,
press `ctrl+s` to save, and the form is ready for the next QSO.

## Live and post mode

The New QSO screen works in one of two modes. Press `ctrl+l` to switch.

- **Live mode** is for logging as you operate. The clock fills in the time,
  and your [rig]({{< relref "/docs/integrations/rig-control.md" >}}) fills in
  the frequency, band and mode. The screen opens in live mode when your rig
  is connected.
- **Post mode** is for logging after the fact, such as from a paper log.
  You type every field yourself. The date starts as today, and the time is
  left blank so you never save a time nobody entered.

In live mode, the time on stops following the clock once you type the
call. Press `ctrl+t` to set it to now again. If you change the frequency or
mode by hand, those fields stop following the rig; press `ctrl+r` to follow
it again.

## Logging a QSO

{{% steps %}}

### Type the call

As you type, jstlogger fills in what it can:

- **Country and zones**: the DXCC entity, continent, CQ and ITU zones,
  shown next to the call (such as `Canada · NA · CQ 4 · ITU 4`).
- **Name, QTH, grid, state, county and email** from your
  [callbook]({{< relref "/docs/integrations/callbook.md" >}}), or from your
  last QSO with the station.
- **Worked before**: a panel lists your recent QSOs with the station and
  tells you if it's a `new call`, `new band` or `new mode`. It also flags a
  QSO that would add to your DXCC: `ATNO` for an entity you've never
  worked (an all-time new one), `new DXCC band` for an entity you haven't
  worked on this band, and `new DXCC mode` for one you haven't worked in
  this kind of mode. The kinds are phone (SSB, AM, FM, digital voice and
  the image modes such as SSTV), CW, and digital (everything else, such as
  FT8 and RTTY). jstlogger doesn't show award totals yet. For those, use
  [LoTW]({{< relref "/docs/integrations/lotw-eqsl.md" >}}), which also keeps
  the official count for DXCC and WAS, or ask an
  [AI agent]({{< relref "/docs/integrations/ai-agents.md" >}}).

Anything you type yourself is never overwritten.

### Fill in the rest

Use `tab` and `shift+tab` to move between fields. The signal reports and
comment are on the **QSO** tab; less common details are on the
[other tabs](#the-tabs).

### Save

Press `ctrl+s` to save and start the next QSO, or `alt+enter` to save and
close the screen. The date and time stay filled in for the next QSO, as on
a paper log, and the cursor goes back to the call.

{{% /steps %}}

Press `esc` to close the screen. If you have unsaved changes, jstlogger
asks before throwing them away.

## The tabs

The form's fields are split across tabs:

| Tab           | Holds                                                          |
| ------------- | -------------------------------------------------------------- |
| **QSO**       | Date, time, call, mode, frequency, band, reports, name, QTH, grid, comment and tags |
| **Station**   | Your side: station profile, callsign, operator, rig, power, grid and park or summit references |
| **General**   | More about the other station: DXCC, zones, state, county, POTA/SOTA/IOTA/WWFF, email, propagation |
| **Satellite** | Satellite name and mode (only shown when the propagation mode is `SAT`) |
| **Notes**     | Free-form notes                                                |
| **QSL**       | QSL sent status, route and message, and LoTW, eQSL and Club Log upload status |

| Key                     | Does                                   |
| ----------------------- | -------------------------------------- |
| `alt+.` / `ctrl+PgDn`   | Next tab                               |
| `alt+,` / `ctrl+PgUp`   | Previous tab                           |
| `alt+1`–`alt+6`         | Go to a tab by its position            |

You can also click a tab to open it.

{{< callout type="info" >}}
**macOS:** the `alt` keys need your terminal to send Option as Meta. In
Terminal, tick *Use Option as Meta key*. In iTerm2, set the Option key to
*Esc+*.
{{< /callout >}}

## Pick lists

Fields with a fixed set of values, such as mode, propagation mode and the
QSL fields, are **pickers**. Each value shows its meaning in grey, such as
`TEP trans-equatorial`.

| Key               | Does                                          |
| ----------------- | --------------------------------------------- |
| `←` / `→`         | Previous / next value                         |
| Typing            | Jump to the first value starting with it      |
| `enter` / `space` | Open a list of every value                    |

In the list, type to filter by code or meaning, so `meteor` finds `MS`.
The Mode list starts with the most popular modes. Picking a submode, such
as FT4, also picks its mode.

## Typing dates and times

All dates and times are UTC. Besides `YYYY-MM-DD` and `HH:MM`, you can use
shortcuts:

| Type             | Means                                         |
| ---------------- | --------------------------------------------- |
| `t`              | Today                                         |
| `y`              | Yesterday                                     |
| `-3`             | 3 days ago                                    |
| `0627`           | June 27 this year (or last year, if that's still to come) |
| `n`              | Now (in a time field)                         |
| `1430`           | 14:30                                         |
| `14`             | 14:00                                         |

When you leave the field, jstlogger writes the date or time out in full, so
you can spot a mistake before saving.

**Date and time off** copy the date and time on until you type in them. If
the time off is earlier than the time on, the date off moves to the next
day.

## Country on saved QSOs

When you save, the country name is filled in from the DXCC entity, in the
form ADIF uses, such as `UNITED STATES OF AMERICA`. A call with no entity,
such as `/MM`, has no country.
