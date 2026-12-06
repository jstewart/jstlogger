---
title: Index format
weight: 3
---

You can choose which columns the [QSO index]({{< relref "/docs/using/qso-index.md" >}})
shows, in what order and how wide, with the `format` setting. It works
like mutt's `index_format`.

## The default

```toml
[index]
format = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %-6m %-5s %-5r %-5b %-*C %-10S"
```

Each `%` code is a column, and anything else is shown as typed. Reading
the default from left to right: the mark, the date, the time, the call, the
mode, the reports sent and received, the band, the country (taking up the
remaining space) and your station callsign.

## Column codes

| Code        | Column                                              |
| ----------- | --------------------------------------------------- |
| `%Z`        | `*` when the QSO is marked                          |
| `%{format}` | Date and time (UTC); see [Dates and times](#dates-and-times) |
| `%c`        | Call                                                |
| `%m`        | Mode, or the submode when there is one              |
| `%s`, `%r`  | Report sent, received                               |
| `%b`        | Band                                                |
| `%f`        | Frequency in MHz, such as `14.074`                  |
| `%C`        | Country                                             |
| `%S`        | Your station callsign                               |
| `%o`        | Operator                                            |
| `%n`        | Name                                                |
| `%g`        | Grid square                                         |
| `%D`        | Distance, in your chosen unit                       |
| `%k`        | Continent                                           |
| `%x`        | DXCC entity number                                  |
| `%L`        | `L` when the station uses LoTW                      |
| `%T`        | Tags                                                |

Write `%%` for a plain `%`.

## Widths and alignment

Put a width between the `%` and the letter to give a column a fixed size:

| Written | Means                                                        |
| ------- | ------------------------------------------------------------ |
| `%10c`  | 10 characters wide, aligned right                            |
| `%-10c` | 10 characters wide, aligned left                             |
| `%-*C`  | Take whatever width is left (only one column can do this)    |
| `%c`    | As wide as the value, so the column won't line up            |

Values too long for their column are cut short with `…`.

## Dates and times

Inside `%{…}`, use these codes:

| Code       | Gives                 | Code       | Gives                     |
| ---------- | --------------------- | ---------- | ------------------------- |
| `%Y`, `%y` | Year: `2026`, `26`    | `%H`, `%M`, `%S` | Hour, minute, second |
| `%m`       | Month: `03`           | `%b`, `%B` | Month name: `Mar`, `March` |
| `%d`, `%e` | Day: `07`, ` 7`       | `%a`, `%A` | Weekday: `Sat`, `Saturday` |
| `%j`       | Day of the year       | `%%`       | A `%`                     |

## Examples

Show the LoTW column and the tags:

```toml
format = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %L %-6m %-5b %-*C %-12T"
```

- **`%L`** shows a colored `L` when the station uploads to LoTW: green
  within 30 days, amber within a year, dim for longer.
- **`%T`** never cuts a tag in half. It shows as many whole tags as fit,
  then `+N` for the rest, such as `pota, sota +3`.

{{< callout type="info" >}}
If the format has a mistake, jstlogger reports it when it starts. Run
`jstlogger --check-config` to check it without starting the app.
{{< /callout >}}
