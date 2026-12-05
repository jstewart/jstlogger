---
title: Configuration reference
weight: 5
---

jstlogger reads its settings from `$XDG_CONFIG_HOME/jstlogger/config.toml`
(`~/.config/jstlogger/config.toml` by default), or from the file named with
`-c`. See [Config file]({{< relref "/docs/getting-started/config-file.md" >}})
for where it lives and how to keep it private.

## Checking your config

```sh
jstlogger --check-config          # validate the config, report any problems, then exit
jstlogger --print-config          # print the effective config as TOML, passwords masked
jstlogger --print-default-config  # print the fully commented example below
```

## Every option

This is the fully commented example that `jstlogger --print-default-config`
prints, with every option jstlogger understands. Copy the parts you need
into your own config; options you leave out keep their defaults.

{{< config-example >}}

The pages for each feature explain its options in more detail:

- `[stations.*]`: station profiles, chosen with `--station` or
  `default_station`; see the Station tab in
  [Showing a QSO]({{< relref "/docs/using/showing-a-qso.md" >}}) and the
  station details in [LoTW and eQSL]({{< relref "/docs/integrations/lotw-eqsl.md" >}})
- `[logbook]`: [Logbook and backups]({{< relref "/docs/using/logbook.md" >}})
- `[index]`: [Index format]({{< relref "/docs/using/index-format.md" >}}) and
  [sorting the index]({{< relref "/docs/using/qso-index.md#sorting-the-index" >}})
- `[ui]`: [Colors]({{< relref "/docs/using/colors.md" >}})
- `[rig]`, `[rig.profiles.*]`: [Rig control]({{< relref "/docs/integrations/rig-control.md" >}})
- `[callbook]`: [Callbook lookup]({{< relref "/docs/integrations/callbook.md" >}})
- `[lotw]`: [LoTW and eQSL]({{< relref "/docs/integrations/lotw-eqsl.md" >}})
- `[listeners.*]`: [Logging from WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}})

## Environment variables

These override the passwords in the config file, so you can keep them out of
it:

| Variable                    | Overrides                  |
| --------------------------- | -------------------------- |
| `JSTLOGGER_QRZ_PASSWORD`    | `[callbook.qrz] password`  |
| `JSTLOGGER_HAMQTH_PASSWORD` | `[callbook.hamqth] password` |
| `JSTLOGGER_LOTW_PASSWORD`   | `[lotw] password`          |

jstlogger also follows the XDG base directories: `XDG_CONFIG_HOME` for the
config file and LoTW certificates, `XDG_DATA_HOME` for the logbook and
`XDG_STATE_HOME` for the debug log.

## Command-line options

Options for a session override the config file for that session only.

| Option                   | What it does                                                        |
| ------------------------ | ------------------------------------------------------------------- |
| `-c`, `--config path`    | Read the config from `path`                                         |
| `-s`, `--station name`   | Use `[stations.name]`, overriding `default_station`                 |
| `--grid`                 | Gridsquare for this session                                         |
| `--operator`             | Operator callsign for this session (defaults to the station's call) |
| `--pota`                 | POTA reference(s) for this session; repeatable or comma-separated   |
| `--sota`, `--iota`, `--wwff` | SOTA, IOTA or WWFF reference for this session                   |
| `--rig profile`          | Use `[rig.profiles.profile]`                                        |
| `--no-rig`               | Turn rig control off for this session                               |
| `--check-config`         | Validate the config, report any problems, then exit                 |
| `--print-config`         | Print the effective config as TOML and exit                         |
| `--print-default-config` | Print the full commented example config and exit                    |
| `--version`              | Print the version and exit                                          |
| `--import-adif path`     | [Import an ADIF file]({{< relref "/docs/integrations/adif.md" >}}), then exit |
| `--export-adif path`     | [Export the logbook as ADIF]({{< relref "/docs/integrations/adif.md" >}}) (`-` for stdout), then exit |
| `--tag tags`             | Tags for `--import-adif` or `--export-adif`                         |
| `--sync-lotw`            | Download the [LoTW user activity feed]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}}), then exit |
| `--sync-lotw-qsos`       | [Sync QSOs with LoTW]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-sync" >}}), then exit |
| `--sync-eqsl`            | Download the eQSL AG member list, then exit                         |
| `--sync-dxcc`            | Download the [DXCC country file]({{< relref "/docs/using/logbook.md" >}}), then exit |
| `--debug`                | Write a [debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}}) |

`jstlogger --help` lists them all.
