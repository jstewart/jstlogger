---
title: ADIF import and export
weight: 5
---

jstlogger reads and writes ADIF `.adi` files from the command line, so you
can bring in a log from another program or hand yours to one. Both commands
use the logbook from your config, run without the TUI and exit when done.

```sh
jstlogger --import-adif log.adi                      # import every QSO in log.adi
jstlogger --import-adif log.adi --tag pota,fd-2026   # ...and tag the new ones
jstlogger --export-adif out.adi                      # export the whole log, oldest first
jstlogger --export-adif out.adi --tag pota           # only QSOs tagged pota
jstlogger --export-adif - > out.adi                  # write ADIF to stdout
```

A summary goes to stderr, such as `jstlogger: imported 298 QSOs, skipped 2
duplicates` or `jstlogger: exported 300 QSOs to out.adi`. With `-`, stdout
carries only the ADIF.

**Tags.** Give `--tag` a comma-separated list or repeat it
(`--tag pota --tag fd-2026`). On import, the tags are applied only to newly
imported QSOs. On export, a QSO is written only if it carries **all** of
the tags, so `--tag pota,fd-2026` exports QSOs tagged both `pota` and
`fd-2026`. `--tag` on its own is an error.

**Duplicates.** A record is a duplicate when its `APP_JSTLOGGER_UUID`
matches a QSO already in the logbook, or when its call, start time (to the
second), band, mode and station callsign match a QSO in the logbook or an
earlier record in the same file. Duplicates are skipped and counted in the
summary. They are **not** updated, and **not** tagged, so importing the same
file twice is harmless, but it won't add tags to QSOs you already have.

**Safety.** An import is all or nothing: if any record is malformed, the
error names the record and field and nothing is imported. The same holds
if the import is interrupted, by Ctrl+C, a crash or a killed process:
either every new QSO is imported or none is, so you can run the import
again. An export is
written to a temporary file next to the target and renamed into place, so
a failed export never leaves a partial file. An existing file is
overwritten.

**Known differences after a round trip.** Importing a file and exporting it
again gives the same QSOs with the same fields and values, apart from these
normalizations:

- 4-digit times (`HHMM`) are written as `HHMMSS`.
- Trailing zeros in `FREQ`, `TX_PWR` and `DISTANCE`, and leading zeros in
  numeric fields, are dropped.
- Frequencies finer than 1 Hz are rounded to the nearest Hz.
- Text values are trimmed, and callsigns, grids, mode and continent are
  upper-cased. `BAND` is lower-cased (`20M` becomes `20m`).
- A unit on `TX_PWR` is dropped and the value given in watts: `10w`
  becomes `10`, `1.5kW` becomes `1500`.
- Field names are upper-cased. Empty fields (`<NAME:0>`) are dropped.
- A data type indicator (the `S` in `<NAME:5:S>`) is not kept.
- Text between fields, such as the `// ...` comments in a LoTW report, is
  ignored.
- The header is replaced with jstlogger's own.
- `QSO_DATE_OFF` is written whenever there is an end time.
- A `QSO_DATE_OFF` without a `TIME_OFF` is ignored.
- Header `USERDEF` definitions are not kept. Their fields still come
  through.
- `BAND` is added when it can be worked out from `FREQ`.
- `DISTANCE` is added, in km to 0.1 km, when a record has none but has
  both a `GRIDSQUARE` and a `MY_GRIDSQUARE`. It is never measured from your
  station's grid, since the QSO may have been logged somewhere else; a
  record without `MY_GRIDSQUARE` gets no `DISTANCE`, even when you later
  edit it, unless you change its grid. A `DISTANCE` in the file is always
  kept.
- `APP_JSTLOGGER_UUID` is added to every record.
- In a LoTW or eQSL download, the card QSL fields are written as LoTW or
  eQSL fields (see "Files from other programs" below).

Every other field is kept as it is, including other programs'
application fields (`APP_N1MM_*`, `APP_LoTW_*`, `app_qrzlog_*`,
`APP_L4ONG_*`) and fields jstlogger has no use for.

**Files from other programs.** jstlogger is tested against files modeled
on exports from LoTW, eQSL, QRZ.com, WSJT-X, N1MM Logger+, Log4OM,
MacLoggerDX and Ham Radio Deluxe (see `testdata/loggers`). A few things to
know:

- Field lengths are read as UTF-8 bytes, as ADIF specifies. A file that
  counts non-ASCII text in characters instead imports the same: a
  non-ASCII value is read in bytes when that leaves only blanks or a `//`
  comment before the next field, and otherwise in characters when that
  does. A length that fits neither way stops the import with an error
  naming the record and field, such as `adif: record 2, field NAME: length
  fits the value neither in bytes nor in characters: length 2`, and nothing
  is imported. A value is never imported cut short, unless the part that
  would be cut off is itself blank or a `//` comment.
- LoTW and eQSL downloads report their own confirmations in the card QSL
  fields. jstlogger recognizes them by the header's `PROGRAMID` and records
  them as LoTW or eQSL confirmations instead of cards:
  - A LoTW report (`PROGRAMID` of `LoTW`): `QSL_RCVD` and `QSLRDATE` become
    `LOTW_QSL_RCVD` and `LOTW_QSLRDATE`, and `QSL_SENT` and `QSLSDATE`
    become `LOTW_QSL_SENT` and `LOTW_QSLSDATE`.
  - An eQSL inbox (`PROGRAMID` of `eQSL.cc DownloadInBox`) lists the eQSLs
    other stations sent you, so its `QSL_SENT` and `QSLSDATE` become
    `EQSL_QSL_RCVD` and `EQSL_QSLRDATE`: an eQSL received.

  A field is left where it is when the record already has the field it
  would become. Other files' `QSL_*` fields stay card confirmations.
- A file that has text before its first field must end that header with
  `<EOH>`, or the import stops with `header has no <EOH>`.
