---
title: Awards
weight: 12
---

jstlogger tracks your progress toward ARRL's **DXCC** award straight from
your logbook: which entities you've worked, which are confirmed, and which
a station on the air right now would add.

## The Awards screen

Press `D` on the QSO index to open it.

```text
DXCC  187 of 340 worked · 142 confirmed (LoTW 131 · card 38)

            mixed      phone      CW         digital    worked / confirmed
All bands   187 / 142  92 / 61    48 / 30    171 / 128
40m         88 / 54    21 / 9     30 / 18    72 / 41
20m         160 / 117  80 / 50    22 / 12    150 / 108
…

Code  Entity                                    Confirmed  Bands     QSOs
   1  CANADA                                    LoTW card  9 bands   412 QSOs
 223  ENGLAND                                   LoTW       7 bands   96 QSOs
…
```

The top line is your DXCC total. Under it, each row is a band (or all
bands together), and each column a mode class: **mixed** is any mode,
**phone** is SSB, AM, FM, digital voice and the image modes (SSTV, ATV,
fax), **CW** is CW, and **digital** is everything else, such as FT8,
FT4, RTTY and PSK31. Each cell shows how many entities you've worked
there, and how many are confirmed.

Below that is every entity you've worked, in name order, with how it's
confirmed (or `worked` if it isn't yet) and how many bands and QSOs you
have with it.

| Key                 | Does                                     |
| ------------------- | ---------------------------------------- |
| `j` / `k` / `↓` / `↑` | Next / previous entity                 |
| `z` / `Z`           | Next / previous page                     |
| `=` / `*`           | First / last entity                      |
| `enter`             | List the QSOs with the entity            |
| `esc` / `q`         | Close the screen                         |

`enter` closes the screen and shows only that entity's QSOs in the index,
using a [`~D` pattern]({{< relref "/docs/using/patterns.md" >}}) such as
`~D 291`. Press `l`, clear the pattern and press `enter` to see every QSO
again.

## What counts

- **Worked** means you have a QSO with the entity. jstlogger uses the
  DXCC entity stored with each QSO, which it fills in from the call when
  you log it.
- **Confirmed** means a QSL received through **LoTW** or by **paper
  card**, the two ARRL accepts. eQSL confirmations don't count toward
  DXCC.
- **Deleted entities**, such as East Germany or Sikkim, are still listed,
  marked `(deleted)`, since your QSOs with them still count for them. They
  aren't part of your totals, which count only the 340 current entities.

To fill in confirmations, sync with
[LoTW]({{< relref "/docs/integrations/lotw-eqsl.md" >}}), and mark paper
cards received on the QSO's QSL tab.

## New-entity alerts

jstlogger also tells you when a contact would add to your DXCC totals:

- On the [New QSO screen]({{< relref "/docs/using/new-qso.md" >}}), the
  worked-before panel shows `ATNO` for an all-time new entity, `new DXCC
  band` for an entity you haven't worked on this band, and `new DXCC mode`
  for one you haven't worked in this mode class.
- With [WSJT-X]({{< relref "/docs/integrations/wsjtx.md" >}}),
  jstlogger can color those calls in the Band Activity window as they're
  decoded.
