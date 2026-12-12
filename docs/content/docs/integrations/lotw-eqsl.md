---
title: LoTW and eQSL
weight: 4
---

jstlogger syncs with the ARRL's [Logbook of The World](https://lotw.arrl.org)
by itself, with no TQSL needed: it uploads your QSOs and brings your
confirmations back. It also shows, for every call, whether the station
uses LoTW and eQSL.

## Setting up LoTW sync

{{% steps %}}

### Export your certificate from TQSL

In TQSL, export your callsign certificate as a `.p12` file **with no
password**. You need one for each callsign you log under.

### Put it where jstlogger can find it

Copy the `.p12` file into `~/.config/jstlogger/lotw/` and make it private:

```sh
chmod 600 ~/.config/jstlogger/lotw/*.p12
```

jstlogger reads the callsign from the certificate itself, so the file name
doesn't matter. It refuses a certificate other users can read, because the
file holds your private key.

### Add your LoTW login to the config

Downloading confirmations needs your LoTW website username and password:

```toml
[lotw]
username = "W1AW"
password = "..."      # or set JSTLOGGER_LOTW_PASSWORD
```

### Check your station details

LoTW needs your grid, zones and, for US stations, your state and
**county**. Add them to your station:

```toml
[stations.home]
callsign = "W1AW"
state    = "CT"
county   = "Hartford"
```

{{% /steps %}}

{{< callout type="info" >}}
Keeping certificates somewhere else? List them in the config instead:

```toml
[lotw.certificates]
W1AW     = "~/certs/W1AW.p12"
"W1AW/4" = "~/certs/W1AW-4.p12"
```

`~/` stands for your home folder. On Windows, `~\` works too.
{{< /callout >}}

## Syncing

Press `W` to sync your whole logbook, or mark some QSOs and press `;w` to
sync just those. After you confirm, jstlogger:

1. **Uploads** every QSO that hasn't been sent to LoTW yet, and marks it
   as sent.
2. **Downloads** your new confirmations and marks the matching QSOs as
   confirmed. Empty grid, state, county and zone fields are filled in from
   the confirmation.

The status line shows the progress, and when it's done, a summary such as
`312 uploaded, 9 skipped (no certificate), 41 confirmed, 2 unmatched`.
Press `esc` to stop a sync; anything already uploaded or downloaded is
kept.

To sync from a script or a cron job, run:

```sh
jstlogger --sync-lotw
```

### Why a QSO is skipped

A QSO isn't uploaded when:

- it has no call, band or mode,
- no certificate matches its station callsign, or
- the certificate is for a different DXCC entity, has expired, or doesn't
  cover the QSO's date.

If you have several certificates for one call, such as after a renewal or
a move, jstlogger picks the right one for each QSO.

### Things to know

{{< callout type="warning" >}}
**Don't sync too often.** The ARRL asks for no more than one sync every
hour or two. jstlogger warns you if your last sync was less than an hour
ago.
{{< /callout >}}

- **"Sent" means LoTW accepted the upload,** not that it was processed.
  LoTW checks uploads later and doesn't report back on each QSO. To upload
  a QSO again, clear its LoTW sent status and sync.
- **`W` only fetches new confirmations,** dated after the latest one in your
  logbook. To recover an older confirmation, mark the QSOs and press `;w`,
  which fetches everything since the earliest marked QSO.
- **Confirmations never add QSOs.** One that matches no QSO in your log is
  counted as unmatched and noted in the
  [debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}}).
- **Your edits are safe.** You can keep working while a sync runs.

## LoTW and eQSL user lists

The `[L]` and `[E]` badges in the
[pager]({{< relref "/docs/using/showing-a-qso.md#status-badges" >}}) show
whether a station uses LoTW, and whether it's an eQSL Authenticity
Guaranteed member. They come from two public lists:

- the ARRL's [LoTW user activity feed](https://lotw.arrl.org/lotw-user-activity.csv), and
- eQSL's [AG member list](https://www.eqsl.cc/qslcard/DownloadedFiles/AGMemberList.txt).

You don't need an account for either. jstlogger downloads them in the
background when you start it, about once a week, and keeps a copy in your
logbook. The badges appear once the first download finishes.

To update them right away:

```sh
jstlogger --sync-lotw-users   # LoTW users
jstlogger --sync-eqsl-ag      # eQSL AG members
```
