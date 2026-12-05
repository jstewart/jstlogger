---
title: Mouse
weight: 9
---

jstlogger is built for the keyboard, but the mouse works too.

| Where             | Click                                  | Scroll wheel                  |
| ----------------- | -------------------------------------- | ----------------------------- |
| QSO index         | Opens the QSO in the pager             | Moves through the QSOs        |
| Pager             | A row in the index strip shows that QSO; a tab opens it | Scrolls the tab |
| New QSO screen    | A tab opens it                         | Scrolls the form              |
| Help window       |                                        | Scrolls the list of keys      |
| Pager badges      | `[Q]` `[H]` `[E]` open the station's page (in terminals that support links) | |

Clicks are ignored while a prompt or the help window is open.

## Selecting text

Because jstlogger uses the mouse, click-and-drag no longer selects text in
most terminals. To select text anyway, hold a modifier key while you drag:

| Terminal                                           | Hold     |
| -------------------------------------------------- | -------- |
| iTerm2                                             | `Option` |
| Most others (xterm, GNOME Terminal, kitty, WezTerm, Alacritty) | `Shift`  |
