---
title: Fast Log Entry
weight: 8
---

`A` in the index opens your editor (`$VISUAL`, then `$EDITOR`, then `vi`)
on an empty buffer, to enter a batch of QSOs at once, such as from a paper
log, in [Fast Log Entry](https://df3cb.com/fle/documentation/) text. The
syntax is [Wavelog's Simple
FLE](https://docs.wavelog.org/user-guide/logbook/simple-fle/): each line
is one QSO, and the date, band, frequency and mode carry over from line to
line until changed.

```
date 2026-11-27
20m ssb
1734 4W7EST
5 HB9HIL 57 55
cw
1800 DJ7NT #JO31
13 dn5ce @Anne <fun qso> k-0003
```

- **Date, band, frequency and mode** lines set what follows: `date
  YYYY-MM-DD`, `day +` (one day forward per `+`), a band such as `20m`, a
  frequency in MHz such as `14.074`, which sets the band too, and a mode
  such as `ssb`, `cw` or `ft8`. Several can share a line, as in `20m ssb`.
  Without a `date` line, the date is today (UTC).
- **QSO lines** start with the UTC time and the call. The first QSO gives
  the full time, `1734`; after that, two digits give the minute and one
  digit its last digit, so `5` means 17:35 and `52` means 17:52. A time
  earlier than the last moves forward into the next hour, and past
  midnight into the next day. A full time never changes the date; use
  `day +` for that.
- **Signal reports** follow the call: sent, then received. A missing
  report is the mode's usual one (59, 599 or -10), one value is the sent
  report, and a single digit is the signal, so `7 3` on SSB means 57 sent
  and 53 received. Digital modes take dB values such as `-4 -12`.
- **Then, in any order:** a grid (`JO31` or `#JO31`), a POTA, WWFF, SOTA
  or IOTA reference (`k-0003`, comma-separated for several parks), `@Name`,
  a `<comment>` and a `[QSL message]`.

Lines that don't parse are ignored. When the editor exits, a dialog lists
the QSOs read, and the ignored lines with why. `s` saves them, `e` reopens
the editor on the same text to fix a mistake, and `esc` discards
everything. The QSOs are saved with the station chosen by `--station` or
`default_station`, and filled in
from the [callbook]({{< relref "/docs/integrations/callbook.md" >}}) as the New QSO screen does, without
overwriting what you entered; when the callbook is unreachable they are
tagged `callbook-pending`. QSOs already in the logbook are skipped, and
the status line says how many were added and skipped. While they are
being saved, `q` doesn't quit, so the batch isn't lost; `ctrl+c` still
does.
