---
title: Showing a QSO
weight: 2
---

`enter` opens the QSO under the cursor in a pager, in the style of
NeoMutt's split pager. Ten index rows stay above it with the QSO
highlighted; set `[index] pager_index_lines` to keep more or fewer, or
`0` for none. In a window too short for them, the strip shrinks so the
top of the QSO tab stays visible. Below them, the QSO tab lists the date
and time (UTC), call, LoTW status, eQSL AG status, band, frequency, mode and submode, the reports sent and received, grid,
distance (in `[logbook] distance_unit`), state, county, name, comment,
country, continent and tags. An empty field shows `—`, so the layout doesn't
shift between QSOs.

Next to the call, the badges `[Q] [H] [E]` link to the station's page on
QRZ, HamQTH and eQSL. In a terminal that supports OSC 8 hyperlinks
(iTerm2, kitty, WezTerm, Ghostty, VTE…), click or Cmd-click a badge to
open it. From the keyboard, `gq`, `gh` and `ge` open the same pages with
`open` on macOS or `xdg-open` on Linux; `esc` after `g` cancels. The
links use the base callsign, so `VE3/W1AW/P` looks up `W1AW`. The badges
are left out when the pager is too narrow for them.

An `[L]` badge follows them when the station uploads to
[LoTW](https://lotw.arrl.org), colored by how recently it last did:
green within 30 days, amber within a year, dim for longer ago. It is not
a link. The LoTW row under the call gives the detail, such as `last
upload 3 days ago`, `—` when the station is not in the feed, or
`lookup failed` (with the error on the status line). Like the other
badges, it uses the base callsign.

The `[E]` badge also shows whether the station is an eQSL Authenticity
Guaranteed (AG) member: bright and bold for a member, dim for a station
that is not one, and its usual color while that is not yet known or the
lookup failed. It stays a link either way. The eQSL AG row, after the
LoTW row, says `yes` for a member, `—` otherwise, or `lookup failed`
(with the error on the status line). It uses the base callsign too.

Both lists are downloaded in the background and stored in the logbook; see [LoTW and eQSL user lists]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}}) for how and when they are refreshed.

`j`/`↓` and `k`/`↑` move to the next or previous QSO in index order
without leaving the pager, and the index rows follow. `q` or `esc` closes
the pager and returns to the index with the cursor where it was. While
the pager is open, `q` closes it instead of quitting; `ctrl+c` still quits.

`tab` and `shift+tab` cycle through the pager's tabs, and the tab bar
shows which one is active; clicking a tab in the tab bar also opens it.
The tab stays the same as you move between QSOs.

`e` edits the QSO shown in the pager, as it does in the index.

As in NeoMutt's pager, `d` deletes the QSO shown, after the same y/N
question as the index, and `t` marks or unmarks it; both then move on to
the next QSO, so you can work through the log while reading it. On the
last QSO, `t` stays put and `d` shows the new last QSO; deleting the only
QSO closes the pager. The mark-prefix works too: `;d` deletes, `;s`
saves, `;y` tags and `;Y` untags the marked QSOs, and `;c` looks them up
in the [callbook]({{< relref "/docs/integrations/callbook.md" >}}) when one is configured, with the same
prompts as in the index, and the pager shows the result. Marking by pattern
(`T`, `ctrl+t`), limiting (`l`), searching (`/`) and jumping (`1`–`9`)
stay in the index, since they change which QSOs are listed or where the
cursor is.

- **QSO** — the details above.
- **Station** — the station callsign, operator, station grid, TX power
  and station name, followed by any `MY_*` ADIF fields such as `MY_RIG`
  or `MY_POTA_REF`. The station name is the one stored on the QSO in its
  `APP_JSTLOGGER_STATION` ADIF field, which records the station it was
  logged from. A QSO without one shows the `[stations.*]` entry whose
  callsign and grid match the QSO's station callsign and grid, ignoring
  case, when exactly one does; otherwise it is blank.
- **QSL** — one row per confirmation (card, LoTW, eQSL…) with its sent
  and received status and dates.
- **ADIF** — every field of the QSO as ADIF name/value pairs, sorted by
  name, which is handy for checking an import.

A tab taller than the pager scrolls: `space` or `pgdown` pages down, `-`
or `pgup` pages up, and `home` and `end` jump to the top and bottom. The
mouse wheel scrolls it three lines at a time.

To resize the pager without editing the config, `+` makes it one row
taller, showing one fewer index row above it, and `_` makes it one row
shorter, showing one more, as vim's `ctrl-w +` and `ctrl-w _` do. The
strip goes from no rows up to half the body. `=` goes back to
`[index] pager_index_lines`. The size lasts until you quit and isn't
written to the config.
