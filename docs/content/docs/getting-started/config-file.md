---
title: Config file
weight: 3
---

jstlogger reads its settings from `$XDG_CONFIG_HOME/jstlogger/config.toml`
(`~/.config/jstlogger/config.toml` by default), or from the file named
with `-c`. On the first run it writes a commented default there.

The config file can hold service passwords, so only you should be able
to read it. jstlogger creates it with mode `0600`, in a directory with
mode `0700`. It doesn't change a file or directory that already exists,
so tighten an older one yourself:

```sh
chmod 700 ~/.config/jstlogger
chmod 600 ~/.config/jstlogger/config.toml
```

At startup, jstlogger warns, but still starts, when group or others can
read the config file. The check is skipped on Windows.
