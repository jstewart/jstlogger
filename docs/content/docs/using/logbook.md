---
title: Logbook and backups
weight: 11
---

Your QSOs live in a single logbook file, created the first time you run
jstlogger:

```text
~/.local/share/jstlogger/logbook.db
```

(or under `$XDG_DATA_HOME` if you set that variable). It's a SQLite
database, so it's one file you can copy or back up like any other.

## Logbook settings

```toml
[logbook]
path          = "/Users/me/Dropbox/logbook.db"   # keep the logbook somewhere else (a full path)
distance_unit = "km"                     # "mi" (the default) or "km"
```

## Your QSOs are safe

Every change is saved completely or not at all. If jstlogger crashes, the
power goes out or you close the terminal mid-save, you lose at most the
change you were making. You never end up with a half-saved QSO or a
damaged logbook.

If a save fails, for example because the disk is full, the New QSO screen
shows the error and keeps what you typed, so you can fix the problem and
save again.

## Automatic backups before upgrades

When a new version of jstlogger needs to update your logbook's format, it
first saves a copy next to it, named like
`logbook.db.bak-v7-20261129T210000Z`, and tells you where. It keeps the
five most recent backups.

If the backup can't be written, jstlogger stops without touching your
logbook.

### Restoring a backup

{{% steps %}}

### Quit jstlogger

### Move the current logbook aside

Move `logbook.db` somewhere safe, along with `logbook.db-wal` and
`logbook.db-shm` if they're there.

### Copy the backup into place

```sh
cp logbook.db.bak-v7-20261129T210000Z logbook.db
```

### Run the version you had before

Run the jstlogger release you used before the upgrade. (A newer release
will upgrade the restored copy again, making a fresh backup first.)

{{% /steps %}}

## The country file

To work out a station's country, continent and zones from its call,
jstlogger uses AD1C's [Big CTY](https://www.country-files.com/big-cty/)
country file. A copy is built in, and jstlogger downloads the latest
version in the background about once a week, so new DXpeditions and
special-event calls are recognized. A new copy is used from the next time
you start jstlogger.

To update it right away, run:

```sh
jstlogger --sync-dxcc
```
