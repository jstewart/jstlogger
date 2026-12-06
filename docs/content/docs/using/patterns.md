---
title: Patterns
weight: 4
---

Patterns pick out QSOs. You type one whenever you
[search, limit or mark]({{< relref "/docs/using/qso-index.md" >}}) the
index. They work like mutt's patterns.

## Quick search

For most searches, just type what you're looking for:

| Type      | Finds                     |
| --------- | ------------------------- |
| `W1AW`    | QSOs with that call       |
| `20m`     | QSOs on 20 meters         |
| `FT8`     | FT8 QSOs                  |
| `Canada`  | QSOs with Canada          |

jstlogger looks for what you typed in the call, band, mode, country, state
and continent.

## Pattern terms

For more control, use a term: `~`, a letter, and usually a value.

| Term       | Matches QSOs…                                              |
| ---------- | ---------------------------------------------------------- |
| `~A`       | All of them                                                |
| `~c CALL`  | Whose call contains `CALL`                                 |
| `~b BAND`  | On a band, such as `~b 20m`                                |
| `~m MODE`  | In a mode or submode, such as `~m FT4`                     |
| `~C NAME`  | With a country, such as `~C Canada` (any capitalization)   |
| `~D CODE`  | In a DXCC entity, by its number, such as `~D 291` for the USA |
| `~s STATE` | With a state or province, such as `~s MA`                  |
| `~o CONT`  | On a continent: `AF`, `AN`, `AS`, `EU`, `NA`, `OC` or `SA`  |
| `~y TAG`   | With a tag                                                 |
| `~d DATES` | Made on certain dates (see below)                          |
| `~Q`       | Confirmed: you've received a QSL through any service       |
| `~Q SVC`   | Confirmed through one service, such as `~Q lotw`           |
| `~S`       | That you've sent a QSL for, through any service            |
| `~S SVC`   | That you've sent a QSL for through one service, such as `~S card` |

The letters are case-sensitive: `~c` is call, `~C` is country, `~d` is dates
and `~D` is DXCC entity.

### QSL status

`~Q` and `~S` work with or without a service. The services are `card`,
`eqsl`, `lotw` and `clublog`, in any capitalization.

| Pattern                 | Finds QSOs…                               |
| ----------------------- | ----------------------------------------- |
| `!~Q`                   | Not confirmed by any means                |
| `!~S`                   | You haven't sent a QSL for at all         |
| `~Q eqsl !~Q lotw`      | Confirmed on eQSL but not on LoTW         |
| `~S lotw !~Q lotw`      | Uploaded to LoTW but not confirmed there  |

A QSL counts as sent once it has actually gone out. One that's only
requested or queued doesn't count yet.

### Dates

Dates are UTC, written `YYYY-MM-DD`:

| Pattern                    | Matches                  |
| -------------------------- | ------------------------ |
| `~d 2026-06-27`            | That day                 |
| `~d 2026-06-27-`           | That day and later       |
| `~d -2026-06-27`           | That day and earlier     |
| `~d 2026-06-01-2026-06-30` | Everything in between    |

## Combining terms

| Write     | To match QSOs that…               | Example                  |
| --------- | --------------------------------- | ------------------------ |
| `A B`     | Match both                        | `~b 20m ~m CW`           |
| `A \| B`  | Match either                      | `~b 20m \| ~b 40m`       |
| `!A`      | Don't match                       | `!~m FT8`                |
| `( )`     | Group terms                       | `~c W1 (~b 20m \| ~b 40m)` |

For example, this finds W1 calls on 20m or 40m that weren't FT8:

```text
~c W1 (~b 20m | ~b 40m) !~m FT8
```

## Tips

- **Values with spaces** go in quotes: `~y "field day"`,
  `~C "Cote d'Ivoire"`.
- **`~s` matches state codes in every country,** so `~s WA` also finds
  Western Australia. Add `~C "United States of America"` to narrow it.
