---
title: ADIF import and export
weight: 5
---

ADIF is the file format every logging program understands. Use it to bring
your log in from another program, or to hand it to one.

## Importing

```sh
jstlogger --import-adif log.adi
```

When it's done, jstlogger tells you what happened, such as
`imported 298 QSOs, skipped 2 duplicates`.

- **Duplicates are skipped**, so importing the same file twice is
  harmless. A QSO counts as a duplicate when its call, start time, band,
  mode and station callsign all match one you already have.
- **It's all or nothing.** If any record in the file is broken, jstlogger
  tells you which one and imports nothing, so you can fix the file and try
  again. The same goes if the import is interrupted.

## Exporting

```sh
jstlogger --export-adif out.adi    # the whole logbook, oldest first
jstlogger --export-adif - > out.adi   # or write to standard output
```

An existing file is replaced. If the export fails partway, the old file is
left as it was.

To export just a few QSOs, mark them in the
[index]({{< relref "/docs/using/qso-index.md#marking-qsos" >}}) and press
`;s`. [Exporting QSOs]({{< relref "/docs/workflows/exporting.md" >}})
walks through it.

## Using tags

Tags let you import or export a group of QSOs, such as an activation or a
contest. Give `--tag` one or more tags, separated by commas:

```sh
jstlogger --import-adif log.adi --tag pota,fd-2026   # tag the QSOs you import
jstlogger --export-adif out.adi --tag pota           # export only QSOs tagged pota
```

- On **import**, only new QSOs are tagged. Duplicates are skipped, so they
  don't get the tags either.
- On **export**, a QSO must have **every** tag you list.

## Files from other programs

jstlogger is tested with files from LoTW, eQSL, QRZ.com, WSJT-X, N1MM
Logger+, Log4OM, MacLoggerDX and Ham Radio Deluxe.

- **LoTW and eQSL downloads** are recognized automatically, and their
  confirmations are recorded as LoTW or eQSL confirmations rather than
  paper QSL cards.
- **Fields jstlogger doesn't use** are kept, including other programs' own
  fields, so they come back out when you export.

{{% details title="What changes after an import and export" closed="true" %}}

Importing a file and exporting it again gives you the same QSOs and the
same fields, tidied up in small ways:

- Times are written with seconds (`1430` becomes `143000`).
- Numbers lose extra zeros, and frequencies are rounded to the nearest Hz.
- Calls, grids, modes and continents are upper-case; bands are lower-case
  (`20M` becomes `20m`).
- Power is given in watts: `10w` becomes `10`, `1.5kW` becomes `1500`.
- Empty fields and comments between fields are dropped.
- The header is replaced with jstlogger's own.
- `BAND` is added when it can be worked out from the frequency.
- `DISTANCE` is added when the record has both grids and no distance of
  its own.
- An end date is written whenever there's an end time.
- Every QSO gets an `APP_JSTLOGGER_UUID`, so jstlogger can recognize it if
  you import it again.

{{% /details %}}

{{% details title="If an import fails with a length error" closed="true" %}}

ADIF counts the length of each value in bytes, but some programs count
characters instead, which differs for names with accents and other
non-English text. jstlogger handles both. If a length fits neither way,
the import stops with an error naming the record and field, such as:

```text
adif: record 2, field NAME: length fits the value neither in bytes nor in characters: length 2
```

Fix that field's length in the file and import again. A file with text
before its first field must end that header with `<EOH>`.

{{% /details %}}
