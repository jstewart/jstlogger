---
title: Fast Log Entry
weight: 8
---

Fast Log Entry (FLE) lets you type a whole batch of QSOs as plain text,
which is the quickest way to enter a paper log or a POTA activation. You
only write what changes from one QSO to the next.

jstlogger uses [Wavelog's Simple FLE](https://docs.wavelog.org/user-guide/logbook/simple-fle/)
syntax, based on [DF3CB's FLE](https://df3cb.com/fle/documentation/).

## An example

```text
date 2026-11-27
20m ssb
1734 4W7EST
5 HB9HIL 57 55
cw
1800 DJ7NT #JO31
13 dn5ce @Anne <fun qso> k-0003
```

This logs four QSOs on 27 November 2026:

| Time  | Call   | Band | Mode | Reports      | Extra                                   |
| ----- | ------ | ---- | ---- | ------------ | --------------------------------------- |
| 17:34 | 4W7EST | 20m  | SSB  | 59 / 59      |                                         |
| 17:35 | HB9HIL | 20m  | SSB  | 57 / 55      |                                         |
| 18:00 | DJ7NT  | 20m  | CW   | 599 / 599    | Grid JO31                               |
| 18:13 | DN5CE  | 20m  | CW   | 599 / 599    | Name Anne, comment "fun qso", POTA park K-0003 |

## Entering QSOs

{{% steps %}}

### Open your editor

Press `A` in the index. Your text editor opens on an empty file (it uses
`$VISUAL`, then `$EDITOR`, then `vi`, or `notepad` on Windows).

### Type the QSOs

Write them in the format below, then save and quit the editor.

### Check and save

jstlogger lists the QSOs it read, and any lines it couldn't understand,
with the reason. Then press:

- `s` to save the QSOs,
- `e` to go back to the editor and fix a mistake, or
- `esc` to throw the whole batch away.

{{% /steps %}}

## The format

Each line either sets something for the QSOs that follow, or is a QSO.

### Setting date, band and mode

These carry on to every QSO below them until you change them:

| Write              | Sets                                              |
| ------------------ | ------------------------------------------------- |
| `date 2026-11-27`  | The date (without one, it's today, UTC)           |
| `day +`            | The next day (`day ++` for two days on)           |
| `20m`              | The band                                          |
| `14.074`           | The frequency in MHz (which sets the band too)    |
| `ssb`, `cw`, `ft8` | The mode                                          |

You can put several on one line, such as `20m ssb`.

### QSO lines

A QSO line starts with the UTC time and the call:

- Give the **full time** on the first QSO: `1734`.
- After that, you can type just the **changed digits**: `5` means 17:35,
  and `52` means 17:52. A time earlier than the last one rolls into the next
  hour.

Then, optionally:

| Write             | Means                                                 |
| ----------------- | ----------------------------------------------------- |
| `57 55`           | Reports sent and received                             |
| `7 3`             | Short for 57 and 53 on SSB                            |
| `-4 -12`          | dB reports for digital modes                          |
| `JO31` or `#JO31` | Grid square                                           |
| `k-0003`          | POTA, WWFF, SOTA or IOTA reference (comma-separate several parks) |
| `@Anne`           | Name                                                  |
| `<fun qso>`       | Comment                                               |
| `[tnx]`           | QSL message                                           |

Without reports, a QSO gets the usual ones for its mode: 59, 599 or -10.

## When the QSOs are saved

- They're logged from the station you chose with `--station`, or your
  `default_station`.
- Missing details are filled in from your
  [callbook]({{< relref "/docs/integrations/callbook.md" >}}), without
  changing anything you typed. If the callbook can't be reached, the QSOs
  are tagged `callbook-pending` so you can fill them in later.
- QSOs already in your logbook are skipped, and the status line tells you
  how many were added and skipped.
