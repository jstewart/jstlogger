---
title: Index format
weight: 3
---

`[index] format` lays out each row of the QSO index, in the style of
mutt's `index_format`. The default reproduces the columns described in
[QSO index]({{< relref "/docs/using/qso-index.md" >}}):

```toml
[index]
format = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %-6m %-5s %-5r %-5b %-*C %-10S"
```

Text in the format is shown as is, and `%%` shows a `%`. Each `%` expando
is a column, written `%[-][width]X`:

- `width` is the column width in cells, up to 255. Longer values are cut
  short with `…`. Without a width, a column is as wide as its value, so it
  doesn't line up with the header or other rows.
- `-` aligns the value left; without it, the value is aligned right.
- `*` in place of a width makes the column take the width that remains.
  At most one column can.

| Expando     | Column                                                   |
|-------------|----------------------------------------------------------|
| `%Z`        | `*` when the QSO is marked                               |
| `%{format}` | start date and time (UTC), in strftime `format`          |
| `%c`        | call                                                     |
| `%L`        | `L` when the station uses LoTW, colored by last upload   |
| `%m`        | mode, or the submode when there is one                   |
| `%s`, `%r`  | report sent, received                                    |
| `%b`        | band                                                     |
| `%f`        | frequency in MHz, e.g. `14.074`                          |
| `%C`        | country                                                  |
| `%S`        | station callsign                                         |
| `%o`        | operator                                                 |
| `%n`        | name                                                     |
| `%g`        | grid square                                              |
| `%D`        | distance, in whole `[logbook] distance_unit`s            |
| `%k`        | continent                                                |
| `%x`        | DXCC entity number                                       |
| `%T`        | tags, sorted alphabetically                              |

A date and time format can use `%Y` `%y` `%m` `%d` `%e` `%j` `%H` `%M`
`%S` `%b` `%B` `%a` `%A` and `%%`. The header row shows each column's
name in the same layout. A format needs at least one expando; an unknown
expando or conversion is reported as a config error at startup.

`%L` is one cell wide unless given a width, and is not in the default
format. Its `L` is colored like the pager's `[L]` badge (green, amber or
dim by how recently the station last uploaded), except on the cursor's
row. It is blank when the station is not in the LoTW feed, while it is
being looked up, when the lookup fails (with the error on the status line)
and when the logbook has no LoTW data.

`%T` is not in the default format either. It lists the QSO's tags sorted
alphabetically, ignoring case. Tags are never cut short: the column shows
as many whole tags as fit and `+N` for the rest, e.g. `pota, sota +3`.
Choose the column's width in the format, e.g. `%-12T`.
