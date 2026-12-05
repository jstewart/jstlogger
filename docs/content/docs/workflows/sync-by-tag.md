---
title: Syncing selected QSOs with LoTW
weight: 4
---

`W` uploads every QSO that hasn't been sent to
[LoTW]({{< relref "/docs/integrations/lotw-eqsl.md" >}}) yet. Sometimes you
want to be choosier: upload a POTA activation or a contest log on its own,
or hold back QSOs you still need to check. Tags make that easy.

## Tag the QSOs as you log them

Give each group of QSOs a tag that says what it is:

- **When importing**, tag the new QSOs as they come in:

  ```sh
  jstlogger --import-adif field-day.adi --tag fd-2026
  ```

- **From WSJT-X**, give the listener its own tags in the config:

  ```toml
  [listeners.wsjtx]
  protocol = "wsjtx"
  address  = "127.0.0.1:2237"
  tags     = ["wsjtx"]
  ```

- **In the app**, mark QSOs with `t` and press `;y` to add a tag. You can
  also type tags in the **Tags** field of the New QSO screen.

## Sync one group

{{% steps %}}

### Mark the group

In the index, press `T` and type the tag as a
[pattern]({{< relref "/docs/using/patterns.md" >}}):

```text
~y fd-2026
```

Every QSO with that tag is marked.

### Sync the marked QSOs

Press `;w` and confirm. jstlogger uploads the marked QSOs that haven't
been sent yet, then downloads their confirmations.

### Check what's left

When the sync finishes, the QSOs that were uploaded, or had already been
sent, are unmarked. Any still marked were skipped, for example because no
certificate covers them. The status line says why.

{{% /steps %}}

## Hold QSOs back until they're checked

To keep QSOs out of LoTW until you've looked them over, tag them
`needs-review` and sync with `;w` instead of `W`:

1. Mark everything you're happy with, leaving out the tagged QSOs:
   press `T` and type `!~y needs-review`.
2. Press `;w`.
3. Once you've checked a QSO, remove its tag: mark it and press `;Y`.

{{< callout type="warning" >}}
`W` syncs **every** unsent QSO in the logbook, tagged or not. Use `;w`
whenever you want to choose.
{{< /callout >}}

## Combine tags with other patterns

Patterns can narrow the group further:

| Pattern                                | Marks                                    |
| -------------------------------------- | ---------------------------------------- |
| `~y pota ~d 2026-11-26`                | POTA QSOs from one day                   |
| `~y cqww-cw ~b 20m`                    | The contest's 20m QSOs                   |
| `~y wsjtx ~d 2026-12-01-`              | WSJT-X QSOs since December 1             |

## Other logbook services

jstlogger syncs directly with LoTW only. For services you upload a file
to, such as eQSL, QRZ.com or Club Log, export the same group of QSOs by
tag and upload the file:

```sh
jstlogger --export-adif fd-2026.adi --tag fd-2026
```

Or mark them in the index and press `;s`. See
[ADIF import and export]({{< relref "/docs/integrations/adif.md#using-tags" >}}).
