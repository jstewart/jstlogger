---
title: Showing a QSO
weight: 2
---

Press `enter` on a QSO in the index to open it in the **pager**. The pager
fills the bottom of the screen with the QSO's details, and a strip of the
index stays above it with the QSO highlighted, like NeoMutt's split
pager.

## Moving between QSOs

You don't have to close the pager to read the next QSO.

| Key                 | Does                                   |
| ------------------- | -------------------------------------- |
| `j` / `k` (or arrows) | Next / previous QSO                  |
| `tab` / `shift+tab` | Next / previous tab                    |
| `space` / `-`       | Scroll the tab down / up a page        |
| `home` / `end`      | Top / bottom of the tab                |
| `q` or `esc`        | Close the pager and go back to the index |

You can also click a tab to open it, or click a row in the index strip to
show that QSO.

## The tabs

| Tab         | Shows                                                                    |
| ----------- | ------------------------------------------------------------------------ |
| **QSO**     | The contact: time, call, band, frequency, mode, reports, grid, distance, name, location, comment and tags |
| **Station** | Your side: station callsign, operator, grid, power, station name and any other `MY_` details, such as your rig or POTA park |
| **QSL**     | Each confirmation (card, LoTW, eQSL) with its sent and received status and dates |
| **ADIF**    | Every field of the QSO exactly as it would be exported, handy for checking an import |

The pager stays on the same tab as you move between QSOs. An empty field
shows `—`.

## Status badges

Next to the call on the QSO tab, badges link to the station and show its
QSL habits at a glance:

- **`[Q]`** opens the station's page on QRZ.com.
- **`[H]`** opens its page on HamQTH.
- **`[E]`** opens its page on eQSL. It's **bright and bold** when the station
  is an eQSL Authenticity Guaranteed (AG) member, and **dim** when it isn't.
- **`[L]`** appears when the station uploads to
  [LoTW](https://lotw.arrl.org), colored by how recently it last did:
  **green** within 30 days, **amber** within a year, **dim** for longer.

The **LoTW** and **eQSL AG** rows under the call spell this out, such as
`last upload 3 days ago`.

To open a badge, click it (or Cmd-click), or press `g` then the badge's
letter: `gq`, `gh` or `ge`. Clicking needs a terminal that supports links,
such as iTerm2, kitty, WezTerm or Ghostty.

{{< callout type="info" >}}
Badges look up the station's home call, so `VE3/W1AW/P` links to `W1AW`.
The LoTW and eQSL lists the badges use are downloaded automatically; see
[LoTW and eQSL user lists]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}}).
{{< /callout >}}

## Working through your log

Some index keys also work in the pager, so you can clean up your log while
reading it:

| Key | Does                                                    |
| --- | ------------------------------------------------------- |
| `e` | [Edit]({{< relref "/docs/using/editing.md" >}}) the QSO |
| `d` | Delete the QSO (after asking), then show the next one   |
| `t` | Mark or unmark the QSO, then show the next one          |
| `;` | Act on the marked QSOs, as in the [index]({{< relref "/docs/using/qso-index.md#marking-qsos" >}}) |

## Resizing the pager

| Key | Does                                          |
| --- | --------------------------------------------- |
| `+` | Make the pager taller (fewer index rows above) |
| `_` | Make the pager shorter (more index rows above) |
| `=` | Go back to the default size                   |

The size lasts until you quit. To change the default, set how many index
rows stay above the pager (`0` hides them):

```toml
[index]
pager_index_lines = 10
```
