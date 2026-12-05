---
title: Finding your DX contacts
weight: 5
---

Want to see just your DX? Use a
[limit]({{< relref "/docs/using/qso-index.md#showing-only-some-qsos-limit" >}})
to hide everything else.

## Show only DX

Press `l` and type a [pattern]({{< relref "/docs/using/patterns.md" >}}):

| To show QSOs…                         | Type                                  |
| ------------------------------------- | ------------------------------------- |
| Outside North America                 | `!~o NA`                              |
| Outside the United States             | `!~C "United States of America"`      |
| With one continent                    | `~o EU` (or `AF`, `AS`, `OC`, `SA`, `AN`) |
| With one country                      | `~C Japan`                            |
| Outside North America, on 10m         | `!~o NA ~b 10m`                       |
| Outside North America, this year      | `!~o NA ~d 2026-01-01-`               |

The status line shows the limit and how many QSOs match, such as
`QSO 1/212 · limit: !~o NA`. To see everything again, press `l` and then
`enter` with nothing typed.

## Sort the DX

With the limit on, press `o` and a key to sort what's left:

- `o C` groups the QSOs by **country**.
- `o o` groups them by **continent**.
- `o b` groups them by **band**.

## Show the distance

Add the `%D` column to your
[index format]({{< relref "/docs/using/index-format.md" >}}) to see how far
away each station was:

```toml
[index]
format = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %-6m %-5b %6D %-*C %-10S"
```

The distance is in miles, or kilometers if you set
`distance_unit = "km"` in `[logbook]`. It needs both your grid and the
other station's.

## Work on your DX QSOs

Once the index is limited to your DX, act on all of it at once:

- **Tag it**: press `T ~A` to mark every QSO shown, then `;y` and a tag
  such as `dx`.
- **Export it**: mark the QSOs and press `;s` to save them to an ADIF file.
- **Sync it with LoTW**: mark the QSOs and press `;w`.

`T ~A` only marks the QSOs the limit shows, so it won't touch the rest of
your log.
