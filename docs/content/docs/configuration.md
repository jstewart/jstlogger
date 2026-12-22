---
title: Configuration reference
weight: 6
---

Everything you can set in jstlogger's
[config file]({{< relref "/docs/getting-started/config-file.md" >}}), and
every command-line option, in one place.

## Config sections

| Section              | Sets up                                    | Explained in |
| -------------------- | ------------------------------------------ | ------------ |
| `[stations.*]`       | Your stations: callsign, grid, zones, location, park references | [Config file]({{< relref "/docs/getting-started/config-file.md" >}}) |
| `[logbook]`          | Where the logbook lives, miles or km       | [Logbook and backups]({{< relref "/docs/using/logbook.md" >}}) |
| `[index]`            | The QSO index's columns, sort and pager size | [Index format]({{< relref "/docs/using/index-format.md" >}}) |
| `[ui]`               | Light or dark background                   | [Colors]({{< relref "/docs/using/colors.md" >}}) |
| `[rig]`              | Your radio                                 | [Rig control]({{< relref "/docs/integrations/rig-control.md" >}}) |
| `[callbook]`         | QRZ.com and HamQTH lookups                 | [Callbook lookup]({{< relref "/docs/integrations/callbook.md" >}}) |
| `[lotw]`             | LoTW sync                                  | [LoTW and eQSL]({{< relref "/docs/integrations/lotw-eqsl.md" >}}) |
| `[listeners.*]`      | Logging from WSJT-X                        | [Logging from WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}}) |

To check your config for mistakes, run `jstlogger --check-config`. To see
the settings jstlogger is actually using, with passwords hidden, run
`jstlogger --print-config`.

### Misspelled and old keys

A key jstlogger doesn't know, such as a typo, is ignored with a warning
that names it:

```text
jstlogger: warning: /home/you/.config/jstlogger/config.toml: unknown key "ui.backgroud"
```

jstlogger still starts, so a config from an older or newer version keeps
working. If a future version renames or removes a key, the old key gets
the same warning rather than stopping jstlogger, and the release notes
say what to use instead. The full-screen display covers warnings while
jstlogger runs, so run `jstlogger --check-config` after editing your config
to see them.

## Every option

This is the example that `jstlogger --print-default-config` prints. Copy
the parts you need into your own config; anything you leave out keeps its
default.

{{< config-example >}}

## Passwords in environment variables

To keep passwords out of the config file, set these instead. They take
priority over the file.

| Variable                    | Replaces                     |
| --------------------------- | ---------------------------- |
| `JSTLOGGER_QRZ_PASSWORD`    | `[callbook.qrz] password`    |
| `JSTLOGGER_HAMQTH_PASSWORD` | `[callbook.hamqth] password` |
| `JSTLOGGER_LOTW_PASSWORD`   | `[lotw] password`            |

## Command-line options

Run `jstlogger --help` for the full list.

### For this session

These change how jstlogger runs this time, without editing the config:

| Option                       | Does                                                  |
| ---------------------------- | ----------------------------------------------------- |
| `-c`, `--config path`        | Use a different config file                           |
| `-s`, `--station name`       | Log from `[stations.name]` instead of your default    |
| `--grid`                     | Your grid square for this session                     |
| `--operator`                 | The operator's callsign, if it isn't the station's    |
| `--pota`                     | Park reference(s), such as `--pota US-1234,US-5678`   |
| `--sota`, `--iota`, `--wwff` | Summit, island or WWFF reference                      |
| `--rig profile`              | Use a different rig profile                           |
| `--no-rig`                   | Turn rig control off                                  |
| `--debug`                    | Write a [debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}}) |

### One-off tasks

These do one job and exit, without opening the app:

| Option                   | Does                                                                |
| ------------------------ | ------------------------------------------------------------------- |
| `--import-adif path`     | [Import an ADIF file]({{< relref "/docs/integrations/adif.md#importing" >}}) |
| `--export-adif path`     | [Export your logbook]({{< relref "/docs/integrations/adif.md#exporting" >}}) (`-` for standard output) |
| `--tag tags`             | With import or export: [tag or pick QSOs]({{< relref "/docs/integrations/adif.md#using-tags" >}}) |
| `--sync-lotw`            | [Sync with LoTW]({{< relref "/docs/integrations/lotw-eqsl.md#syncing" >}}) |
| `--sync-lotw-users`      | Update the [LoTW user list]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}}) |
| `--sync-eqsl-ag`         | Update the [eQSL AG member list]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}}) |
| `--sync-dxcc`            | Update the [country file]({{< relref "/docs/using/logbook.md#the-country-file" >}}) |
| `--backup [path]`        | [Back up your logbook]({{< relref "/docs/using/logbook.md#backing-up-your-logbook" >}}) |
| `--mcp`                  | [Let an AI agent read your log]({{< relref "/docs/integrations/ai-agents.md" >}}); the agent's app starts this itself |
| `--mcp-write`            | With `--mcp`: [let the agent log, edit and tag QSOs]({{< relref "/docs/integrations/ai-agents.md#letting-the-agent-change-your-log" >}}) |
| `--check-config`         | Check the config for mistakes                                       |
| `--print-config`         | Print the settings in use (passwords hidden)                        |
| `--print-default-config` | Print the example config with every option                          |
| `--version`              | Print the version                                                   |
