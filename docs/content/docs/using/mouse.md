---
title: Mouse
weight: 9
---

jstlogger turns on the terminal's mouse reporting while a logbook is
open, so the wheel and clicks work the same in every terminal.

In the index, the wheel moves the cursor three QSOs per step, loading
rows as it goes, and clicking a QSO opens it in the pager, as `enter`
does. In the pager, clicking a row in the index strip above it shows
that QSO, as `j` and `k` would. In the pager and the New QSO screen,
clicking a tab switches to it, and the wheel scrolls the tab. While the
[help window]({{< relref "/docs/using/keybindings.md#help" >}}) is open, the wheel scrolls it instead. Clicks do
nothing while a prompt or the help window is open or a prefix key, `;`
or `g`, is waiting for its second key.

With mouse reporting on, click-drag no longer selects text in most
terminals, the index included. Hold a modifier to select text anyway:
Option-drag in iTerm2, Shift-drag in many others, such as xterm, GNOME
Terminal, kitty, WezTerm and Alacritty.
