---
title: Logbook and backups
weight: 11
---

Your QSOs live in a single logbook file, created the first time you run
jstlogger:

```text
~/.local/share/jstlogger/logbook.db
```

(or under `$XDG_DATA_HOME` if you set that variable). On Windows, `~` is
your user folder, `C:\Users\<you>`. It's a SQLite
database. To copy it safely, use [`--backup`](#backing-up-your-logbook)
rather than copying the file yourself.

## Logbook settings

```toml
[logbook]
path          = "/Users/me/Dropbox/logbook.db"   # keep the logbook somewhere else (a full path)
distance_unit = "km"                     # "mi" (the default) or "km"
```

On Windows, put the path in single quotes: `path = 'D:\Logs\logbook.db'`.

## Your QSOs are safe

Every change is saved completely or not at all. If jstlogger crashes, the
power goes out or you close the terminal mid-save, you lose at most the
change you were making. You never end up with a half-saved QSO or a
damaged logbook.

If a save fails, for example because the disk is full, the New QSO screen
shows the error and keeps what you typed, so you can fix the problem and
save again.

## Backing up your logbook

Run:

```sh
jstlogger --backup
```

jstlogger saves a copy next to your logbook, named like
`logbook.db.backup-20261129T210000Z`, tells you where it went, and exits.
You can run it while jstlogger is open in another terminal: the copy
includes every QSO saved so far.

To put the copy somewhere else, such as a USB stick or a synced folder,
give a folder or a file name:

```sh
jstlogger --backup /Volumes/BACKUP/             # into a folder, with the usual name
jstlogger --backup ~/Dropbox/logbook-2026.db    # to this exact file
```

jstlogger never overwrites an existing file, and only you can read the
copy. It doesn't delete old copies either, so clear them out now and then.

{{% details title="Why not just copy logbook.db?" closed="true" %}}

While jstlogger is running, your latest QSOs can sit in a separate
`logbook.db-wal` file for a while before they're written into
`logbook.db`. Copying `logbook.db` on its own can miss them. `--backup`
always gets everything, in one file.

{{% /details %}}

### Backups and ADIF exports

An [ADIF export]({{< relref "/docs/workflows/exporting.md#export-everything" >}})
is also worth keeping, because any logging program can read it. But it
isn't a complete backup: it leaves out your tags. A `--backup` copy keeps
everything, but only jstlogger can read it. Keeping both is a good habit.

## Automatic backups before upgrades

When a new version of jstlogger needs to update your logbook's format, it
first saves a copy next to it, named like
`logbook.db.bak-v7-20261129T210000Z`, and tells you where. It keeps the
five most recent backups.

If the backup can't be written, jstlogger stops without touching your
logbook.

## Restoring a backup

These steps work for a `--backup` copy or an automatic one.

{{% steps %}}

### Quit jstlogger

### Move the current logbook aside

Move `logbook.db` somewhere safe, along with `logbook.db-wal` and
`logbook.db-shm` if they're there.

### Copy the backup into place

```sh
cp logbook.db.backup-20261129T210000Z logbook.db
```

### Start jstlogger

If you're restoring an automatic backup to undo an upgrade, run the
jstlogger release you used before it. (A newer release will upgrade the
restored copy again, making a fresh backup first.)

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
