---
name: qsl-chaser
description: Find which of the user's QSOs in their jstlogger log aren't confirmed, and say what to do about each, such as wait for LoTW, upload, email or send a card. Use when the user asks which QSOs aren't confirmed, who to send a QSL card to, whether to wait for LoTW, or how to clear a QSL backlog. For how close they are to DXCC, WAS or WAZ, or whom to ask for a QSL to finish one of them, use award-progress instead. Not for logging or editing QSOs.
---

# QSL chaser

Help the user get missing confirmations, whether or not they're after an
award, using jstlogger's MCP tools. The tools count and look up; you sort
the QSOs into what to do next.

## 1. Work out the scope

Pick out what the question limits itself to: dates, band, mode, country,
tag, or one service (LoTW, eQSL, card or Club Log). With none, use the whole
log.

Turn the scope into a search pattern. For example, "last month on 20m" in
December 2026 is `~d 2026-11-01-2026-11-30 ~b 20m`. Dates are UTC.

## 2. Count before listing

Add the confirmation terms to the scope, then call `log_stats` with the
pattern to say how many QSOs there are before listing any:

- Not confirmed by any service: `!~Q`
- Sent to LoTW but not confirmed there: `~S lotw !~Q lotw`
- Not confirmed, and never sent to LoTW: `!~S lotw !~Q`
- Card sent, no card back: `~S card !~Q card`

Group the count by band, or by month for a wide date range, to show where
the backlog is. If nothing matches, say so and stop.

## 3. Sort the QSOs by what to do

Fetch the QSOs with `search_qsos`, newest first, a page at a time. Look up
the calls with `lookup_call`, at most ten of them. With more calls, look up
the most useful ones (step 4) and say how many weren't looked up.

Then put each QSO in one group, by what the station uses:

- **Uses LoTW, but the user hasn't sent the QSO to LoTW.** Upload first:
  LoTW confirms a QSO only once both sides have uploaded it. jstlogger's
  LoTW sync uploads it.
- **Uses LoTW and has uploaded since the QSO.** Compare the station's last
  LoTW upload, from `lookup_call`, with the QSO's date. If the station has
  uploaded since but the QSO still isn't confirmed, the two logs probably
  disagree on the band, mode or time. Show what the user logged, with
  `get_qso`, so they can check it.
- **Uses LoTW, but hasn't uploaded since the QSO.** If the QSO is recent,
  wait. If the station hasn't uploaded in months, a short email may help.
- **eQSL Authenticity Guaranteed member, not on LoTW.** eQSL can confirm
  it. Whether an eQSL counts toward an award is in `award_progress`'s
  description; say so when it matters to the user rather than guessing.
- **On neither list.** Send a card. Uploading to LoTW won't help here.
- **"unknown".** The list was never downloaded, so the answer isn't known.
  Suggest downloading the LoTW and eQSL lists in jstlogger, and put these
  QSOs last.

## 4. Put new ones first

QSOs that would add something new come first. Call `award_progress` for
DXCC, WAS, WAZ and WAC, and look at what each lists as worked but not
confirmed. A QSO with one of those entities, states, zones or continents
would add to an award once it's confirmed. Say which award it helps.

Only use `award_progress` to rank the QSOs. If the user asks how close they
are to an award, that's the award-progress skill's job.

## 5. Keep it short

Lead with the total, then one line for each group with a few calls and the
count of the rest:

> 42 QSOs from November aren't confirmed. 18 haven't been sent to LoTW yet:
> upload those first. 12 are with stations that use LoTW and uploaded
> recently, such as K1ABC and W9XYZ: wait. 7 would need a card, including
> VP2MAA, a new DXCC entity. The other 5 couldn't be checked because the
> eQSL list was never downloaded.

Don't list hundreds of rows. Offer to show a whole group if the user wants
it.

## Example questions

- "Which of my QSOs from last month still aren't confirmed?"
- "Who should I send cards to?"
- "Which unconfirmed QSOs are with stations that use LoTW?"
