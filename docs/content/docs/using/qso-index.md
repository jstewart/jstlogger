---
title: QSO index
weight: 1
---

The QSO index is the first thing you see when jstlogger starts: a list of
every QSO in your logbook, newest first. If you've used mutt or NeoMutt,
it works the same way as the message index.

## What's on screen

Each row is one QSO, with these columns:

| Column         | Shows                                                    |
| -------------- | -------------------------------------------------------- |
| Date and time  | When the QSO started, in UTC                             |
| Call           | The station you worked                                   |
| Mode           | The mode, or the submode when there is one (`FT4`, not `MFSK`) |
| Sent, Rcvd     | The signal reports                                       |
| Band           | The band                                                 |
| Country        | The station's DXCC entity                                |
| Station        | Your callsign for the QSO                                |

A `*` at the start of a row means the QSO is marked. You can choose
different columns; see [Index format]({{< relref "/docs/using/index-format.md" >}}).

Above the key hints at the bottom, the **status line** shows where you
are, such as
`QSO 12/4,567 · 3 marked`, and any messages.

## Moving around

| Key                   | Moves to                       |
| --------------------- | ------------------------------ |
| `j` / `k` (or arrows) | Next / previous QSO            |
| `z` / `Z`             | Next / previous page           |
| `=` / `*`             | First / last QSO               |
| `1`–`9`               | A QSO by its row number        |

Press `enter` to [open the QSO]({{< relref "/docs/using/showing-a-qso.md" >}})
under the cursor. [Keybindings]({{< relref "/docs/using/keybindings.md" >}})
lists every key.

## Searching

Press `/`, type a [pattern]({{< relref "/docs/using/patterns.md" >}}) such
as a callsign, and press `enter` to jump to the next QSO that matches.

- `n` jumps to the next match, and `N` searches the other way.
- `alt+/` searches backward.
- A search that reaches the end of the list wraps around to the start.

## Showing only some QSOs (limit)

To list only the QSOs you're interested in, press `l` and type a
[pattern]({{< relref "/docs/using/patterns.md" >}}). For example, `~b 20m`
shows only 20m QSOs. The status line shows the limit, such as
`QSO 2/57 · limit: ~b 20m`.

To show every QSO again, press `l` and then `enter` with nothing typed.

{{< callout type="info" >}}
If no QSO matches the pattern, the index stays as it was.
{{< /callout >}}

## Sorting the index

Press `o` to sort, or `O` to sort in reverse, then the key for a field:

| Key | Sorts by  | Key | Sorts by  |
| --- | --------- | --- | --------- |
| `d` | Date      | `C` | Country   |
| `c` | Call      | `s` | State     |
| `b` | Band      | `o` | Continent |
| `m` | Mode      |     |           |

`o` sorts from the smallest value up: oldest first, A to Z, and bands by
frequency (160m before 20m before 70cm). So `o d` puts your oldest QSO
first, and
`O d` goes back to newest first. QSOs with no value, such as no state,
always come last.

The sort lasts until you quit. To start with a different sort every time,
set it in the config:

```toml
[index]
sort = "reverse-date"   # date, call, band, mode, country, state or continent; add "reverse-" to flip it
```

## Marking QSOs

Mark QSOs to act on several at once: delete them, tag them, save them to
an ADIF file, or look them up in the callbook.

- `t` marks or unmarks the QSO under the cursor.
- `T` marks every QSO that matches a pattern, and `ctrl+t` unmarks them.
  Both only touch the QSOs the current limit shows.

Then press `;` followed by what to do with the marked QSOs:

| Keys | Does                                                                       |
| ---- | -------------------------------------------------------------------------- |
| `;d` | Delete them                                                                |
| `;y` | Add a tag                                                                  |
| `;Y` | Remove a tag                                                               |
| `;s` | Save them to an ADIF file                                                  |
| `;c` | Fill them in from the [callbook]({{< relref "/docs/integrations/callbook.md" >}}) |
| `;w` | Sync them with [LoTW]({{< relref "/docs/integrations/lotw-eqsl.md" >}})   |

Marks are cleared when you quit.
