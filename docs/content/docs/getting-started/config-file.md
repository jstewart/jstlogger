---
title: Config file
weight: 3
---

jstlogger keeps its settings in a single TOML file. The first time you run
it, jstlogger creates a short, commented config for you at:

```text
~/.config/jstlogger/config.toml
```

(or `$XDG_CONFIG_HOME/jstlogger/config.toml` if you set that variable). On
Windows, `~` is your user folder, so the file is
`C:\Users\<you>\.config\jstlogger\config.toml`. To use a different file,
start jstlogger with `-c path/to/config.toml`.

{{< callout type="info" >}}
**Windows paths:** put a path in single quotes in the config, such as
`path = 'C:\Users\me\logbook.db'`. In double quotes a backslash starts an
escape, so `"C:\Users\me"` is an error. Forward slashes also work:
`"C:/Users/me/logbook.db"`.
{{< /callout >}}

## Set up your station

The new config asks for two things: your callsign and your grid square.
Fill them in under `[stations.home]`:

```toml
[stations.home]
name       = "Home QTH"
callsign   = "W1AW"
gridsquare = "FN31pr"
```

Then start jstlogger again. To check the file for mistakes without
starting the app, run `jstlogger --check-config`.

## See every option

To print every setting jstlogger understands, with comments, run:

```sh
jstlogger --print-default-config
```

The same file is on the
[Configuration reference]({{< relref "/docs/configuration.md" >}}) page.
Copy the parts you need into your own config.

## Keep it private

The config can hold your QRZ.com, HamQTH and LoTW passwords, so jstlogger
creates it readable only by you, and warns at startup if other users can
read it. If you created the file yourself, make it private with (on macOS
and Linux):

```sh
chmod 700 ~/.config/jstlogger
chmod 600 ~/.config/jstlogger/config.toml
```

{{< callout type="info" >}}
To keep passwords out of the file entirely, set them as
[environment variables]({{< relref "/docs/configuration.md#passwords-in-environment-variables" >}})
instead.
{{< /callout >}}
