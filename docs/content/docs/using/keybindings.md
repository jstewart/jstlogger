---
title: Keybindings and help
weight: 5
---

## Keybindings

The index keys follow NeoMutt's generic menu.

| Key                       | Action                                             |
| ------------------------- | -------------------------------------------------- |
| `j` / `↓`                 | Next QSO                                           |
| `k` / `↑`                 | Previous QSO                                       |
| `z` / `PgDn` / `→`        | Next page                                          |
| `Z` / `PgUp` / `←`        | Previous page                                      |
| `]` / `[`                 | Half a page down / up                              |
| `>` / `<`                 | Scroll the view one line down / up                 |
| `H` / `M` / `L`           | Top / middle / bottom of the page                  |
| `=` / `Home`              | First QSO                                          |
| `*` / `End`               | Last QSO                                           |
| `1`–`9`                   | Jump to a QSO by its row number                    |
| `t`                       | Mark or unmark the QSO, then move to the next one  |
| `T`                       | Mark the QSOs matching a pattern                   |
| `ctrl+t`                  | Unmark the QSOs matching a pattern                 |
| `l`                       | Limit the index to the QSOs matching a pattern     |
| `o` / `O`                 | Sort the index / sort it in reverse                |
| `ctrl+l`                  | Reload the index and redraw the screen             |
| `enter`                   | [Show the QSO]({{< relref "/docs/using/showing-a-qso.md" >}}) in the pager        |
| `e`                       | [Edit the QSO]({{< relref "/docs/using/editing.md" >}})                     |
| `A`                       | [Enter QSOs as FLE]({{< relref "/docs/using/fast-log-entry.md" >}}) in `$EDITOR`  |
| `W`                       | [Sync the logbook with LoTW]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-sync" >}})           |
| `r`                       | [Set the rig]({{< relref "/docs/integrations/rig-control.md" >}})                        |
| `?` / `F1`                | [Show every key]({{< relref "/docs/using/keybindings.md#help" >}})                            |
| `q` / `ctrl+c`            | Quit                                               |

Keys are case-sensitive. `ctrl+l` keeps the cursor on the same QSO if it
still exists, and redraws the whole screen, which fixes a display the
terminal has drawn wrong. `r` is only available when rig control is on, and
`W` only when [LoTW]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-sync" >}}) is configured. In
a prompt, press `enter` to submit or `esc` to cancel.

## Help

The footer shows the most used keys of the screen you're on. `?` opens
a keybinds window over the screen that lists every key in effect there,
in groups such as navigation, marks and rig. In the New QSO screen, its
pick lists and prompts, where `?` is typed as text, `F1` opens it
instead; `F1` works everywhere.

`/` starts a filter: typing narrows the list by key or description, so
`mark` finds the mark keys and `ctrl+t` finds what it does. `enter`
keeps the filter and `esc` clears it; `↑`/`↓` and `ctrl+p`/`ctrl+n`
scroll while you type. Otherwise `j`/`k`, `↑`/`↓`, `ctrl+p`/`ctrl+n` and
the mouse wheel scroll, and `PgUp`/`PgDn` move a page. `esc`, `enter`,
`?` or `F1` closes the window, returning to the screen as it was. The
window only lists keys: none of them runs from it, and no key reaches
the screen behind it, except `ctrl+c`, which quits.
