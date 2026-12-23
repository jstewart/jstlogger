---
name: award-progress
description: Report progress toward the DXCC, WAS (Worked All States) and WAZ (Worked All Zones) amateur radio awards from the user's jstlogger log, and suggest what to chase next. Use when the user asks how close they are to one of these awards, which entities, states or zones they still need or haven't confirmed, or whom to ask for a QSL to finish one of these awards. Not for other awards, contest scores, or questions about a single QSO.
---

# Award progress

Answer questions about DXCC, WAS and WAZ from the user's log, using
jstlogger's MCP tools. The tools count; you explain.

## 1. Work out what is being asked

Pick out four things from the question:

- **Award:** DXCC, WAS or WAZ.
- **Band:** such as 20m. Leave it out for all bands.
- **Mode class:** phone, CW or digital. Leave it out for mixed, which is
  every mode. A single mode such as FT8 or SSB isn't a class: use digital for
  FT8 and phone for SSB, and say so.
- **Station callsign:** only when the user names one of their own calls, for
  a log that covers several calls or locations.

When no award is named, as in "How am I doing on awards?", call the tool once
for each of the three awards and give one line for each. Ask which to look at
more closely.

For any other award, such as VUCC, IOTA or POTA, say this skill covers only
DXCC, WAS and WAZ. Don't guess at that award's count.

## 2. Get the numbers from `award_progress`

Always call `award_progress`. Never count entities, states or zones yourself
from `search_qsos` or `log_stats`: those count QSOs, and the award rules about
which confirmations, bands and modes count live in the tool.

If the tool rejects a band or class, pass on what it says. For example, 60m
doesn't count toward DXCC or WAS.

The result includes a breakdown by band and class. Use it to answer "Which
band am I strongest on?" without more calls.

## 3. Lead with the number that matters

Start with confirmed against the goal, then worked but not confirmed:

> You have 87 of the 100 DXCC entities confirmed, and 9 more worked but not
> confirmed. Those 9 would put you at 96.

Then name the unconfirmed items, and the missing ones if there are only a few.
When `truncated` is true, the lists are partial: say so, and call again with a
higher limit if the user wants every item.

For a single band, the goal is still the all-band one. Say that some
single-band awards need fewer.

## 4. Suggest next steps, easiest first

**Worked but not confirmed.** A confirmation is all that's missing, so these
come first.

1. Find the QSOs with `search_qsos`. For DXCC, use the entity's country name
   as the log spells it (`log_stats` by country lists them). For WAS, use the
   state code, with the country: `~s VT ~C "United States of America"`. There's
   no pattern for a CQ zone, so for WAZ name the zone and move on.
2. Check up to five of the calls with `lookup_call`:
   - Uses LoTW and uploaded recently: the confirmation may just be waiting.
     Make sure the QSO was uploaded to LoTW, then wait.
   - Uses LoTW but hasn't uploaded in months: a polite email may help.
   - Not on LoTW: send a QSL card.
   - "unknown": the LoTW list was never downloaded. Suggest downloading it in
     jstlogger.

**Never worked.** Name the missing items. Use the breakdown to suggest bands
where the user is already active. For DXCC, suggest `worked_before` to check
whether a station heard on the air would be a new entity, band or mode. It
doesn't know about states or zones.

Keep it short: a handful of concrete steps, not a list of every item.

## 5. State the limits

End with one or two lines on these, when they apply:

- This is an estimate from the log. The sponsor, ARRL for DXCC and WAS and CQ
  for WAZ, keeps the official count, and the tool doesn't know about credits
  already granted. LoTW's award page shows what LoTW has credited.
- Some QSOs were left out. When a `skipped` count isn't zero, say how many and
  why: for example, "12 US QSOs have no state logged, so they can't count
  toward WAS." Suggest editing those QSOs in jstlogger. The `skipped` counts
  cover the whole log, every band and mode, so don't say they are on the band
  or class asked about.
- Deleted DXCC entities aren't in the counts. Mention any the result lists.

## Example questions

- "How close am I to DXCC?"
- "Which states do I still need on 40m?"
- "Who should I ask for a QSL card to finish WAS?"
- "What CQ zones am I missing on CW?"
