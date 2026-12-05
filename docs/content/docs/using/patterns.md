---
title: Patterns
weight: 4
---

Patterns follow mutt's. A term is `~` followed by a case-sensitive letter
and, for most letters, a value:

| Term       | Matches                                                       |
| ---------- | ------------------------------------------------------------- |
| `~A`       | Every QSO                                                     |
| `~c CALL`  | Call contains `CALL`                                          |
| `~b BAND`  | Band is `BAND`, e.g. `~b 20m`                                 |
| `~m MODE`  | Mode or submode is `MODE`, so `~m FT4` matches MFSK/FT4       |
| `~y TAG`   | Carries the tag `TAG`                                         |
| `~C NAME`  | Country is `NAME`, ignoring case, e.g. `~C Canada`            |
| `~s STATE` | State or province is `STATE`, e.g. `~s MA`                    |
| `~o CONT`  | Continent is `CONT`: `AF`, `AN`, `AS`, `EU`, `NA`, `OC`, `SA` |
| `~d RANGE` | Started within `RANGE` (see below)                            |

`~s` matches the ADIF state code of any country, so `~s WA` also matches
Western Australia; add `~C "United States of America"` to narrow it.

`RANGE` is in UTC dates, `YYYY-MM-DD`: `D` is that day, `D-` is from `D`
on, `-D` is through `D`, and `D1-D2` is `D1` through `D2`.

Terms side by side must all match; `|` matches either side and `!` negates
the term after it. `!` binds tightest, then side by side, then `|`, and
parentheses group:

```text
~c W1 (~b 20m | ~b 40m) !~m FT8
```

A value ends at a space, `(`, `)` or `|`; quote it with double or single
quotes to include those, as in `~y "field day"`, where a backslash escapes
the next character. The space between a term and its value is optional.

As in mutt's simple search, input with none of `~ ! | ( ) " '` is a bare
value matched against the default fields, as if typed as
`~c V | ~b V | ~m V | ~C V | ~s V | ~o V`. So `W1AW` finds the call, `20m`
the band and `Canada` the country. To match a value containing any
of those characters, use its term, as in `~C "Cote d'Ivoire"`.
