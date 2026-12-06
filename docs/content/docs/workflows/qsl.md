---
title: Following up on QSLs
weight: 7
---

Which QSOs still need a QSL sent? Which ones are still waiting on a
confirmation? Use a
[limit]({{< relref "/docs/using/qso-index.md#showing-only-some-qsos-limit" >}})
with the `~S` (sent) and `~Q` (received) pattern terms to find out.

## Find what needs doing

Press `l` and type a [pattern]({{< relref "/docs/using/patterns.md" >}}):

| To show QSOs…                                 | Type                    |
| --------------------------------------------- | ----------------------- |
| You haven't sent a QSL for at all             | `!~S`                   |
| You haven't uploaded to LoTW                  | `!~S lotw`              |
| You haven't sent a card for                   | `!~S card`              |
| Not confirmed by any means                    | `!~Q`                   |
| Sent but not confirmed yet                    | `~S !~Q`                |
| Uploaded to LoTW but not confirmed there      | `~S lotw !~Q lotw`      |
| Confirmed on eQSL but not on LoTW             | `~Q eqsl !~Q lotw`      |
| Confirmed by any means                        | `~Q`                    |

The services are `card`, `eqsl`, `lotw` and `clublog`. Leave the service
off to mean any of them.

The status line shows how many QSOs match, such as
`QSO 1/38 · limit: !~Q`. To see everything again, press `l` and then
`enter` with nothing typed.

## Narrow it down

Add more terms to focus on what matters to you:

| To show…                                      | Type                         |
| --------------------------------------------- | ---------------------------- |
| Unconfirmed QSOs from this year               | `!~Q ~d 2026-01-01-`         |
| Unconfirmed QSOs on 6m                        | `!~Q ~b 6m`                  |
| Unconfirmed DX                                | `!~Q !~o NA`                 |
| Unconfirmed QSOs with one country             | `!~Q ~C Japan`               |
| LoTW uploads still waiting after a month      | `~S lotw !~Q lotw ~d -2026-11-06` |

Then press `o C` to group what's left by country, or `o b` by band.

## Catch up

Once the index shows the QSOs you want to follow up on:

- **Upload them to LoTW**: press `T ~A` to mark every QSO shown, then
  `;w` to [sync them]({{< relref "/docs/integrations/lotw-eqsl.md#syncing" >}}).
  This uploads any that haven't been sent and fetches new confirmations.
- **Recover older LoTW confirmations**: marking QSOs and pressing `;w` also
  fetches every confirmation since the earliest marked QSO, which `W` alone
  won't do.
- **Record a card you've mailed**: select the QSO, press `e` and set the
  QSL sent status on the QSL tab.
- **Keep a to-do list**: mark the QSOs and press `;y` to tag them, such as
  `qsl-todo`. Later, `~y qsl-todo !~Q` shows which of them are still
  outstanding.

`T ~A` only marks the QSOs the limit shows, so it won't touch the rest of
your log.

## Before you chase a confirmation

Open a QSO and check its badges in the
[pager]({{< relref "/docs/using/showing-a-qso.md#status-badges" >}}). A
green `[L]` means the station uploaded to LoTW recently, so a confirmation
there is likely. A dim one, or none at all, means a card or eQSL may be the
better bet.

{{< callout type="info" >}}
A QSL counts as **sent** once it has actually gone out. One that's only
requested or queued doesn't count yet, so it still shows up under `!~S`.
{{< /callout >}}
