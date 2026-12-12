---
title: Exporting QSOs
weight: 6
---

Export QSOs as an ADIF file to upload them to a logbook service such as
QRZ.com, Club Log, eQSL or POTA, to send a contest log, or to keep a
backup. There are three ways to choose what goes in the file:

| To export…                         | Use                                                  |
| ---------------------------------- | ---------------------------------------------------- |
| Any QSOs you pick                  | [Mark them and save](#mark-and-save-in-the-app) in the app |
| Every QSO with a tag               | [`--export-adif` with `--tag`](#export-by-tag-from-the-command-line) |
| Your whole logbook                 | [`--export-adif`](#export-everything) on its own     |

## Mark and save in the app

{{% steps %}}

### Mark the QSOs

In the [index]({{< relref "/docs/using/qso-index.md" >}}), mark the QSOs
you want, in whichever way is quickest:

- **One at a time:** move to a QSO and press `t`. The cursor moves on, so
  you can press `t` repeatedly to mark a run of QSOs.
- **By pattern:** press `T` and type a
  [pattern]({{< relref "/docs/using/patterns.md" >}}), such as
  `~d 2026-11-28` for one day's QSOs.

Marked QSOs have a `*` at the start of the row, and the status line counts
them, such as `QSO 1/367 · 12 marked`.

### Press `;s`

jstlogger asks where to save them:

```text
Save marked QSOs to: ~/Desktop/contest.adi
```

Type a file name and press `enter`. `~/` stands for your home folder (on
Windows, `~\` works too); a name on its own is saved in the folder you
started jstlogger from.

If the file already exists, jstlogger asks before replacing it.

### Check the status line

It tells you how many QSOs were saved and where, such as
`Saved 12 QSOs to /Users/you/Desktop/contest.adi`.

{{% /steps %}}

The QSOs stay marked after saving, so you can go on to tag them (`;y`) or
[sync them with LoTW]({{< relref "/docs/workflows/sync-by-tag.md" >}})
(`;w`). To clear the marks, press `ctrl+t` and type `~A`.

### Handy patterns for marking

| Pattern                       | Marks                                     |
| ----------------------------- | ----------------------------------------- |
| `~d 2026-11-28`               | One day's QSOs                            |
| `~d 2026-11-01-2026-11-30`    | A month's QSOs                            |
| `~y pota`                     | QSOs with a tag                           |
| `~m FT8 ~b 20m`               | 20m FT8 QSOs                              |
| `!~o NA`                      | [DX]({{< relref "/docs/workflows/dx.md" >}}) outside North America |

{{< callout type="info" >}}
To see what you're about to mark first, press `l` and type the pattern to
limit the index to it. Then `T ~A` marks everything shown, and nothing
else.
{{< /callout >}}

## Export by tag from the command line

If you [tag]({{< relref "/docs/workflows/sync-by-tag.md" >}}) your QSOs as
you go, such as by contest or activation, export a group without opening
the app:

```sh
jstlogger --export-adif cqww-cw.adi --tag cqww-cw
```

With several tags, a QSO must have all of them:

```sh
jstlogger --export-adif out.adi --tag pota,us-1234
```

## Export everything

```sh
jstlogger --export-adif logbook.adi
```

This is a good way to keep your log in a form any logging program can
read. It isn't a complete backup, though: tags aren't in the file. To
keep everything, [back up the logbook]({{< relref "/docs/using/logbook.md#backing-up-your-logbook" >}})
itself.

## What's in the file

- QSOs are written **oldest first**, with every field jstlogger has for
  them, including fields from other programs.
- Each QSO carries an `APP_JSTLOGGER_UUID`, so if you import the file back
  into jstlogger, the QSOs are recognized and skipped instead of
  duplicated.
- A failed export never leaves a half-written file behind.

See [ADIF import and export]({{< relref "/docs/integrations/adif.md" >}})
for how jstlogger reads and writes ADIF.
