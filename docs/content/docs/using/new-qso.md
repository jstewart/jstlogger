---
title: Entering a QSO
weight: 6
---

## New QSO tabs

`a` opens the New QSO screen, whose fields are split across the QSO,
Station, General, Satellite, Notes and QSL tabs. The Satellite tab is
shown only while the propagation mode is `SAT`.

| Key                   | Action                                      |
| --------------------- | ------------------------------------------- |
| `alt+.` / `ctrl+PgDn` | Next tab, wrapping to the first             |
| `alt+,` / `ctrl+PgUp` | Previous tab, wrapping to the last          |
| `alt+1`–`alt+6`       | Go to a tab by its position in the tab bar  |

`alt+.` and `alt+,` sit on the `>` and `<` keys and work on keyboards
without PgUp and PgDn. They work in any field, including Notes, without
typing a character. On macOS, the `alt` keys need the terminal to send
Option as Meta (Esc+): in Terminal, tick *Use Option as Meta key*; in
iTerm2, set the Option key to *Esc+*.

Clicking a tab in the tab bar also opens it. A form taller than the
window scrolls to keep the field being typed in on screen; the mouse
wheel scrolls it three lines at a time, and the next key press scrolls
back to that field.

## Pickers

Mode, submode, propagation mode, antenna path and the QSL fields are
pickers: they hold one of the values ADIF defines. A picker shows its
ADIF code followed by what it means in grey, such as `‹ G › grayline` or
`TEP trans-equatorial`, so a tab reads at a glance. In a narrow window
the meaning is cut short before the code.

| Key               | Action                                         |
| ----------------- | ---------------------------------------------- |
| `←` / `→`         | Previous or next value, in ADIF's order        |
| typing            | Jump to the first value starting with the text |
| `enter` / `space` | Open a list of every value and what it means   |

A space typed after other text is part of the code, as in `VARA HF`,
rather than opening the list.

In the list, typing filters by code or meaning, so `meteor` finds `MS`
and `bureau` finds `B`. `↑`/`↓` move, `enter` picks, `esc` closes
without a change and `tab` moves on to the next field. The Mode list
starts with the most used modes (SSB, CW, FT8, FT4, FM, AM, RTTY, PSK31
and JS8); picking a submode there, such as FT4, also picks its mode,
MFSK.

## Dates and times

Dates and times are UTC. In post mode, the New QSO screen opens with the
date set to today; the time on is left blank, so a QSO is never saved at
a time nobody entered. After a `ctrl+s` save, the date and time on stay
for the next QSO, as when typing in a paper log, and the cursor moves to
Call.

Besides `YYYY-MM-DD` and `YYYYMMDD`, dates take short forms:

| Typed            | Date                                                      |
| ---------------- | --------------------------------------------------------- |
| `t`              | Today                                                     |
| `y`              | Yesterday                                                 |
| `-N`             | N days ago, e.g. `-3`                                     |
| `MMDD` / `MM-DD` | That day this year, or last year if it's later than today |

Besides `HH:MM`, `HH:MM:SS`, `HHMM` and `HHMMSS`, times take `n` for now
and an hour on its own, such as `14` for 14:00. On leaving a date or time
field, its value is rewritten in full (`1430` becomes `14:30`, `t`
today's date), so a mistake shows before the save.

Date off and time off copy the date and time on, shown in grey, until
you type in them; clearing one starts the copying again. When the time
off is earlier than the time on, the date off moves to the next day. A
copied value is saved as shown, and isn't an unsaved change. In live
mode the clock fills in all four fields as before, and an edited QSO
keeps its own date and time off.

## Country and zones

As the call is typed, the New QSO screen looks it up in the
[country file]({{< relref "/docs/using/logbook.md" >}}) and fills in DXCC, continent, CQ zone and ITU
zone on the General tab. The entity also shows after the call on the
QSO tab, such as `Canada · NA · CQ 4 · ITU 4`, before its LoTW status.
A value typed by hand is never overwritten; changing the call updates
the fields that were filled in, and a call with no entity, such as an
unknown prefix or `/MM`, clears them.

On save, the QSO's country is filled in from its DXCC code, with the
name as ADIF lists it, such as `UNITED STATES OF AMERICA` for 291. DXCC
0, which is no entity, leaves the country empty. Editing a QSO keeps the
country it has unless the DXCC code changes, so a country an ADIF import
brought in stays as it was.

The New QSO screen also fills in the name, QTH, grid, state, county and
email from the [callbook]({{< relref "/docs/integrations/callbook.md" >}}), in the same way: typed values
are kept, and a changed call replaces what was filled in.
