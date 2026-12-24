---
name: log-review
description: Find QSOs in the user's jstlogger log whose details are missing or look wrong, so the user can fix them in jstlogger. Use when the user asks to check or clean up their log or an import, why a QSO or their US QSOs don't count for an award, or which QSOs have no state, zone or entity. Not for award totals or what to chase next (award-progress), unconfirmed QSOs (qsl-chaser), or logging and editing QSOs.
---

# Log review

Find QSOs that need fixing and say what to fix, using jstlogger's MCP
tools. The tools decide what is wrong; you put it in order and explain it.
You only report. Never say you changed a QSO: the user fixes them in
jstlogger.

## 1. Work out the scope

Pick out what the question limits itself to:

- **The whole log**, when nothing is named.
- **Dates**, such as "last month": a pattern like `~d 2026-11-01-2026-11-30`.
  Dates are UTC.
- **An import**, by its tag: `~y "contest 2026"`. If the user says "my last
  import" without naming it, use `list_tags` to find the likely tag, and say
  which one you picked.
- **One of the user's station callsigns**, for a log that covers several.

## 2. Start with what costs award credit

Call `award_progress` for DXCC, WAS, WAZ and WAC, with the station
callsign if the user named one. Each result has `skipped` counts and
`skipped_qsos`, the QSOs behind them, each with the reason it was left out.

Lead with the counts, for example:

> 14 US QSOs have no state, so they can't count toward WAS. 3 QSOs have no
> DXCC entity.

The same QSO can be skipped by several awards, such as a QSO with no
entity. List each QSO once, and say which awards it costs.

`award_progress` covers the whole log. When the scope is dates, keep only
the skipped QSOs in that range. When it's a tag, keep only the ones
`search_qsos` finds with the tag's pattern.

QSOs through a satellite or a repeater, or on a band an award doesn't
count, are left out on purpose. Mention them only if the user asks why a
QSO doesn't count; there's nothing to fix.

## 3. Check the details

Call `check_qsos` with the scope's pattern, or none for the whole log. It
finds:

- a band that doesn't match the frequency, or no band logged
- a frequency outside every amateur band
- likely duplicates: the same call, band and mode within a few minutes.
  For an import, these are often QSOs that were already in the log.

Report only what the tools return. Don't add problems of your own, such as
a signal report or grid that looks odd, and don't guess a missing state,
zone or entity: the user knows what they logged.

## 4. List what to fix, most useful first

1. QSOs an award skips for a missing state, zone, entity or continent.
   Fixing these can add to an award.
2. Likely duplicates. The user decides which copy to delete.
3. Bands and frequencies that disagree.

For each, give what the user needs to find the QSO in jstlogger: call,
date and time in UTC, and band, then what to fix. With more than a handful
in a group, give a few and the count of the rest, and offer to list them
all. Use `get_qso` for one QSO only when the user wants its details.

When `skipped_truncated` or `truncated` is true, the lists are partial: say
so, and call again with a higher limit if the user wants every QSO.

If nothing turns up, say the log looks clean for these checks, and say what
was checked.

## Example questions

- "Why don't all my US QSOs count for WAS?"
- "Check my last import for problems."
- "Which QSOs have no state or zone?"
