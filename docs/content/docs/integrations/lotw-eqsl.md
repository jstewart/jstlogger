---
title: LoTW and eQSL
weight: 4
---

## LoTW sync

jstlogger uploads QSOs to the ARRL's [Logbook of The
World](https://lotw.arrl.org) and brings confirmations back, without
TQSL. It signs the uploads itself with your LoTW callsign certificate.

Uploads need a certificate for each station callsign, exported from TQSL
as a `.p12` file **with no password**. Put it in
`~/.config/jstlogger/lotw/` (or `$XDG_CONFIG_HOME/jstlogger/lotw/`), where
jstlogger finds every `.p12` and reads the callsign from the certificate
itself, or name it in the config. The file holds your private key, so
jstlogger refuses one that group or others can read; run `chmod 600` on
it. Downloading confirmations needs your LoTW username and password.

```toml
[lotw]
username = "W1AW"
password = "..."                         # Or set JSTLOGGER_LOTW_PASSWORD

[lotw.certificates]                      # Callsign -> .p12, overriding the default directory
W1AW     = "~/certs/W1AW.p12"
"W1AW/4" = "~/certs/W1AW-4.p12"

[stations.home]
callsign = "W1AW"
state = "CT"
county = "Hartford"                      # LoTW needs the county for US stations
```

The station details LoTW wants (grid, zones, state, county or province)
come from each QSO, and from its station profile where the QSO has none.
A callsign can have several certificates, such as after a renewal or a
move; each QSO is signed with the one whose DXCC entity and QSO dates fit
it.

`W` syncs the whole logbook, and `;w` the marked QSOs only. After a y/N
question, jstlogger:

1. **Uploads** each QSO whose LoTW sent status is empty, `N`, `R` or `Q`,
   in batches, showing `Uploading 120/450… esc to stop`. A QSO is skipped
   when it has no call, band or mode, when no certificate covers its
   station callsign, when the certificate is for another DXCC entity or
   has expired, or when the QSO date is outside the certificate's QSO
   dates. Uploaded QSOs are marked sent today.
2. **Downloads** the confirmations, showing `Downloading confirmations…`.
   Each one is matched to a QSO by station callsign, call, band, mode and
   a start time within 15 minutes, and marks it received. Empty grid,
   state, county, zones and DXCC fields are filled in from the
   confirmation; values the QSO already has are kept. A confirmation that
   matches no QSO is counted and written to the [debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}}),
   or to stderr with `--sync-lotw-qsos`, and is never added as a new QSO.
   With `;w`, only confirmations for the station and call of a marked QSO
   are counted.

The status line then sums it up, such as `312 uploaded, 9 skipped (no
certificate), 41 confirmed, 2 unmatched`. `esc` stops a sync; uploads
LoTW has accepted and confirmations already downloaded are still saved.
QSOs you edit while a sync runs keep your edits. A bad
login, a network failure or an unreadable certificate stops it too, with
the reason. With `;w`, a sync that finishes unmarks the QSOs it uploaded
or found already sent, and leaves the skipped ones marked. A sync that
stops early leaves every QSO marked, so pressing `;w` again retries it. To sync from a script or
cron job, run `jstlogger --sync-lotw-qsos`, which prints the same summary.
Only one sync, with LoTW or the callbook (`;c`), runs at a time.

Some things to know:

- **Sent means accepted for processing.** LoTW checks uploads later and
  gives no answer for each QSO, so a QSO it rejects still shows as sent.
  To upload one again, clear its LoTW sent status and sync.
- **Confirmations are fetched incrementally.** `W` only asks for
  confirmations newer than the latest LoTW received date in the logbook,
  including dates set by hand or by an ADIF import. A confirmation dated
  before that is never fetched. To recover one, mark its QSOs and press
  `;w`, which asks for every confirmation of QSOs since the earliest marked
  one.
- **Don't sync too often.** The ARRL asks for no more than one sync every
  hour or two; the y/N question warns when the last one was less than an
  hour ago.

## LoTW and eQSL user lists

The LoTW data comes from the ARRL's
[user activity feed](https://lotw.arrl.org/lotw-user-activity.csv),
stored in the logbook. When the TUI starts and the stored copy is more
than a week old (or there is none yet), it is refreshed in the
background; the `[L]` badge in the
[pager]({{< relref "/docs/using/showing-a-qso.md" >}}) appears once the
first download finishes. A
failed refresh shows `LoTW sync failed: …` on the status line and keeps
the stored copy. To refresh it now, run:

```sh
jstlogger --sync-lotw   # prints e.g. "LoTW: 237123 users (2 rows skipped)"
```

The download is conditional, so an unchanged feed costs no download and
prints `LoTW: feed unchanged`.

The AG data comes from eQSL's
[AG member list](https://www.eqsl.cc/qslcard/DownloadedFiles/AGMemberList.txt),
stored in the logbook and refreshed in the background like the LoTW feed
when it is more than a week old. A failed refresh shows `eQSL sync
failed: …` on the status line and keeps the stored copy. To refresh it
now, run:

```sh
jstlogger --sync-eqsl   # prints e.g. "eQSL: 199457 AG members (850 rows skipped)"
```

An unchanged list prints `eQSL: AG list unchanged`.
