---
title: Running a different station
weight: 1
---

A **station** describes your side of the QSO: the callsign you sign, where
you are, and which rig you use. If you operate from more than one place,
or under more than one call, set up a station for each and switch between
them.

## Set up your stations

Add a `[stations.<name>]` section to your
[config file]({{< relref "/docs/getting-started/config-file.md" >}}) for
each one. Only `callsign` and `gridsquare` are required.

```toml
default_station = "home"   # used when you don't pick one

[stations.home]
name        = "Home QTH"
callsign    = "W1AW"
gridsquare  = "FN31pr"
state       = "CT"
county      = "Hartford"
rig_profile = "ic7300"

[stations.portable]
name        = "Portable"
callsign    = "W1AW/P"
gridsquare  = "FN32"
rig_profile = "portable"

[stations.club]
name       = "Club station"
callsign   = "W1ABC"
gridsquare = "FN31"
```

| Setting            | What it's for                                            |
| ------------------ | -------------------------------------------------------- |
| `name`             | A label for the station, stored on each QSO              |
| `callsign`         | The callsign you sign from this station                  |
| `gridsquare`       | Your grid square, used for distances                     |
| `state`, `county`, `city` | Where you are; LoTW needs the county for US stations |
| `dxcc`, `cq_zone`, `itu_zone` | Your DXCC entity and zones                    |
| `rig_profile`      | Which [rig profile]({{< relref "/docs/integrations/rig-control.md" >}}) to use |
| `pota_references`, `sota_reference`, `iota_reference`, `wwff_reference` | Parks, summits and islands you're operating from |

## Pick a station when you start

jstlogger uses your `default_station` unless you choose another:

```sh
jstlogger --station portable
```

Every QSO you log this session, from the New QSO screen or
[Fast Log Entry]({{< relref "/docs/using/fast-log-entry.md" >}}), gets
that station's callsign, grid and references. (An
[ADIF import]({{< relref "/docs/integrations/adif.md" >}}) keeps the
station details that are in the file.)

To change a detail for just this session, add it after the station:

```sh
jstlogger --station portable --grid FN42
```

## Switch station for one QSO

On the New QSO screen, the **Station** tab has a picker listing all your
stations, starting with the one you started with. Pick another to log that
QSO from it. Its callsign, grid and references replace what was on the
tab.

## Check which station a QSO used

Open the QSO in the [pager]({{< relref "/docs/using/showing-a-qso.md" >}})
and switch to the **Station** tab. It shows the station name, callsign,
operator and grid the QSO was logged with.

To see the station callsign in the index, include the `%S` column in your
[index format]({{< relref "/docs/using/index-format.md" >}}). The default
format already does.

{{< callout type="info" >}}
QSOs [logged from WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}})
take your callsign and grid from WSJT-X's settings, not from your
jstlogger station.
{{< /callout >}}
