---
title: Activating a POTA park
weight: 3
---

When you activate a park for [Parks on the Air](https://parksontheair.com),
every QSO needs your park reference. jstlogger adds it for you, from the
command line or from a station set up for portable operating.

## Start a session in the park

{{% steps %}}

### Start jstlogger with your park reference

```sh
jstlogger --station portable --pota US-1234
```

For a two-fer, list every park, separated by commas:

```sh
jstlogger --station portable --pota US-1234,US-5678
```

If your grid isn't the one in your station's config, add `--grid`:

```sh
jstlogger --station portable --pota US-1234 --grid EN72
```

### Log your QSOs

Use the [New QSO screen]({{< relref "/docs/using/new-qso.md" >}}) as you
go, or write them down and enter them afterwards with
[Fast Log Entry]({{< relref "/docs/using/fast-log-entry.md" >}}). Either
way, each QSO gets your park reference. Check it on the **Station** tab.

### Tag the activation (optional)

Mark the activation's QSOs and press `;y` to tag them, such as
`pota-us-1234`. That makes them easy to find and export later.

{{% /steps %}}

{{< callout type="info" >}}
The park you're activating is saved in the ADIF field `MY_POTA_REF`. A
**hunter's** park, the one the other station is in, goes in `POTA_REF`.
In Fast Log Entry, type the other station's park on the QSO line, such as
`k-0003`.
{{< /callout >}}

## Save a park you visit often

If you activate the same park regularly, put it in a station so you don't
have to type it:

```toml
[stations.park]
name            = "Local park"
callsign        = "W1AW/P"
gridsquare      = "FN31"
pota_references = ["US-1234"]
```

Then start jstlogger with `--station park`. A `--pota` on the command line
replaces the station's parks for that session.

SOTA, WWFF and IOTA work the same way, with `--sota`, `--wwff` and
`--iota`, or `sota_reference`, `wwff_reference` and `iota_reference` in a
station.

## Upload your log

Export the activation as ADIF and upload it to POTA:

```sh
jstlogger --export-adif us-1234.adi --tag pota-us-1234
```

Or mark the QSOs in the index and press `;s` to save them to a file. See
[ADIF import and export]({{< relref "/docs/integrations/adif.md" >}}).

{{< callout type="warning" >}}
QSOs [logged from WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}})
don't get your park reference: they take your side of the QSO from
WSJT-X. For a digital activation, check the exported file before you
upload it.
{{< /callout >}}
