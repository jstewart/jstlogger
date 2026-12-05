---
title: Colors
weight: 10
---

jstlogger takes its colors from your terminal's theme, so it fits in with
whatever you already use. It works out whether your terminal has a light
or dark background and picks colors that are easy to read on it.

## If the colors look wrong

Some setups, often through tmux or ssh, don't tell jstlogger which
background you have, so it assumes a dark one. If you use a light
background and the colors are hard to read, set it in the config:

```toml
[ui]
background = "light"   # "auto" (the default), "dark" or "light"
```

## Without colors

If you turn colors off, for example by setting `NO_COLOR`, the selected row
is shown in reverse video so you can still see where you are.
