---
title: Colors
weight: 10
---

jstlogger takes most of its colors from your terminal's theme. On
startup it asks the terminal whether the background is light or dark,
and on a light background it swaps the grays, yellows and oranges for
darker ones that read well on white. Until the terminal answers, or if
it never does (some tmux and ssh setups don't pass the question on),
jstlogger uses the colors for a dark background.

If the colors are wrong for your terminal, set the background in the
config:

```toml
[ui]
background = "light"   # "auto" (the default) | "dark" | "light"
```

The row under the cursor is a gray bar that keeps the row's colors, such
as the LoTW column's. With colors turned off (for example with `NO_COLOR`
set), it is shown in reverse video instead, so it stays visible.
