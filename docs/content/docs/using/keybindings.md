---
title: Keybindings and help
weight: 5
---

jstlogger is built to be driven from the keyboard. The keys follow
NeoMutt's where they can, so they'll feel familiar if you use mutt or vim.

## Getting help in the app

You don't need to memorize anything:

- The **footer** at the bottom of the screen shows the most-used keys for
  the screen you're on.
- **`?`** opens a window listing every key that works on the current screen.
  In the New QSO screen, where `?` types a character, use **`F1`** instead.
  `F1` works everywhere.

In the help window, press `/` and type to filter the list, such as `mark`
to find the marking keys. Press `esc` to close it.

{{< callout type="info" >}}
Keys are case-sensitive: `t` and `T` do different things.
{{< /callout >}}

## QSO index

### Moving around

| Key                  | Does                               |
| -------------------- | ---------------------------------- |
| `j` / `↓`            | Next QSO                           |
| `k` / `↑`            | Previous QSO                       |
| `z` / `PgDn` / `→`   | Next page                          |
| `Z` / `PgUp` / `←`   | Previous page                      |
| `]` / `[`            | Half a page down / up              |
| `>` / `<`            | Scroll the view one line down / up |
| `H` / `M` / `L`      | Top / middle / bottom of the page  |
| `=` / `Home`         | First QSO                          |
| `*` / `End`          | Last QSO                           |
| `1`–`9`              | Jump to a QSO by its row number    |

### Finding QSOs

| Key            | Does                                                  |
| -------------- | ----------------------------------------------------- |
| `/`            | Search forward for a [pattern]({{< relref "/docs/using/patterns.md" >}}) |
| `alt+/`        | Search backward                                       |
| `n` / `N`      | Next match / next match the other way                 |
| `l`            | Show only the QSOs matching a pattern (limit)         |
| `o` / `O`      | Sort / sort in reverse                                |

### Working with QSOs

| Key       | Does                                                       |
| --------- | ---------------------------------------------------------- |
| `enter`   | [Show the QSO]({{< relref "/docs/using/showing-a-qso.md" >}}) |
| `a`       | [Log a new QSO]({{< relref "/docs/using/new-qso.md" >}})   |
| `A`       | [Enter several QSOs as text]({{< relref "/docs/using/fast-log-entry.md" >}}) |
| `e`       | [Edit the QSO]({{< relref "/docs/using/editing.md" >}})    |
| `d`       | Delete the QSO (asks first)                                |

### Marking

| Key      | Does                                              |
| -------- | ------------------------------------------------- |
| `t`      | Mark or unmark the QSO, then move to the next one |
| `T`      | Mark the QSOs matching a pattern                  |
| `ctrl+t` | Unmark the QSOs matching a pattern                |
| `;d`     | Delete the marked QSOs                            |
| `;y` / `;Y` | Tag / untag the marked QSOs                    |
| `;s`     | Save the marked QSOs to an ADIF file              |
| `;c`     | Fill in the marked QSOs from the [callbook]({{< relref "/docs/integrations/callbook.md" >}}) |
| `;w`     | Sync the marked QSOs with [LoTW]({{< relref "/docs/integrations/lotw-eqsl.md" >}}) |

### Everything else

| Key            | Does                                                      |
| -------------- | --------------------------------------------------------- |
| `D`            | Show your [DXCC awards]({{< relref "/docs/using/awards.md" >}}) progress |
| `W`            | Sync the logbook with [LoTW]({{< relref "/docs/integrations/lotw-eqsl.md" >}}) (when set up) |
| `r`            | Open the [rig window]({{< relref "/docs/integrations/rig-control.md" >}}) (when rig control is on) |
| `ctrl+l`       | Reload the index and redraw the screen                    |
| `?` / `F1`     | Show every key                                            |
| `q` / `ctrl+c` | Quit                                                      |

## Pager

See [Showing a QSO]({{< relref "/docs/using/showing-a-qso.md" >}}).

| Key                   | Does                                         |
| --------------------- | -------------------------------------------- |
| `j` / `k`             | Next / previous QSO                          |
| `tab` / `shift+tab`   | Next / previous tab                          |
| `space` / `-`         | Page down / up                               |
| `home` / `end`        | Top / bottom of the tab                      |
| `gq` / `gh` / `ge`    | Open the station on QRZ.com / HamQTH / eQSL  |
| `e` / `d` / `t`       | Edit / delete / mark the QSO                 |
| `+` / `_` / `=`       | Taller / shorter / default pager size        |
| `q` / `esc`           | Close the pager                              |

## New QSO screen

See [Entering a QSO]({{< relref "/docs/using/new-qso.md" >}}).

| Key                     | Does                                      |
| ----------------------- | ----------------------------------------- |
| `tab` / `shift+tab`     | Next / previous field                     |
| `alt+.` / `alt+,`       | Next / previous tab                       |
| `alt+1`–`alt+6`         | Go to a tab                               |
| `ctrl+s`                | Save, and start the next QSO              |
| `alt+enter`             | Save and close                            |
| `ctrl+l`                | Switch between live and post mode         |
| `ctrl+t`                | Set the time on to now (live mode)        |
| `ctrl+r`                | Follow the rig again (live mode)          |
| `ctrl+g`                | Edit the comment, notes or QSL message in your text editor |
| `esc`                   | Close (asks first if there are changes)   |

In a prompt anywhere in the app, `enter` submits and `esc` cancels.
