---
title: Logbook and backups
weight: 11
---

QSOs are stored in a SQLite database at `$XDG_DATA_HOME/jstlogger/logbook.db`
(`~/.local/share/jstlogger/logbook.db` by default). It is created on first
run and its schema is upgraded automatically at startup. Set
`[logbook] path` in the config to keep it somewhere else, and
`distance_unit = "km"` to work in kilometers instead of miles.

**Backups before upgrades:** before a new jstlogger upgrades an existing
logbook's schema, it writes a consistent copy of the database next to it,
named after the schema version it upgraded from and the time in UTC, for
example `logbook.db.bak-v7-20261129T210000Z`. It prints the backup's path
when it starts. A brand-new logbook, or one that is already up to date,
gets no backup. If the backup can't be written, jstlogger leaves the
logbook untouched and exits with an error. Backups get mode `0600`, and
jstlogger keeps the five most recent and deletes older ones.

To restore a backup:

1. Quit jstlogger.
2. Move `logbook.db` aside, along with `logbook.db-wal` and
   `logbook.db-shm` if they exist.
3. Copy the backup to `logbook.db`, for example
   `cp logbook.db.bak-v7-20261129T210000Z logbook.db`.
4. Run the jstlogger release you used before the upgrade. A newer
   release upgrades the restored copy again at startup, taking a fresh
   backup first.

**Interrupted saves:** every change to the logbook is a single
transaction, so it is saved whole or not at all. This covers saving a
QSO with its fields and tags, editing one, deleting or tagging several
at once, and an import. A crash, a power cut or a killed process loses at
most the change in progress; it never leaves a half-saved QSO or a
damaged logbook. When jstlogger is told to quit, by Ctrl+C, `SIGTERM` or
closing the terminal (`SIGHUP`), it lets saves already in progress finish
before closing the logbook. A LoTW sync keeps each QSO it has already
updated. If a save fails, for example because the disk is full or the
logbook file is read-only, the New QSO screen shows the error and keeps
what you typed, so you can fix the problem and save again.

The logbook also keeps a copy of AD1C's
[Big CTY](https://www.country-files.com/big-cty/) country file, which
maps callsigns to DXCC entities, continents and CQ and ITU zones. The
program has a copy built in for the first run; when the TUI starts and
the stored copy is more than a week old, it downloads the latest release
in the background. AD1C updates it every few weeks for new DXpeditions
and special-event calls. The copy is read once at startup, so a newly
downloaded one is used from the next launch. To refresh it now, run:

```sh
jstlogger --sync-dxcc   # prints e.g. "DXCC: 6331 prefixes, 21430 exception calls"
```

The download is conditional, so an unchanged file costs no download and
prints `DXCC: country file unchanged`.
