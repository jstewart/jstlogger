// Package awards tells what a QSO would add toward operating awards, and how
// far along each award is.
//
// CheckDXCC reports whether a QSO with a DXCC entity, on a band and in a
// mode, would be an all-time new entity, or new for the entity on the band or
// in the mode's class (phone, CW or digital). CheckProgress counts what is
// worked, confirmed and missing for ARRL's DXCC and WAS and CQ's WAZ, overall
// and by band and mode class. Each reads the logbook with one query that
// groups the QSOs: logbook.Store.Slots, which is quick enough to run as you
// type, and logbook.Store.AwardSlots, which also keeps apart the services that
// confirmed them.
//
// The counts are a guide, and the sponsors keep the official ones. The
// logbook doesn't know which credits you have been granted or have applied
// for, nor can it check every rule:
//
//   - WAS wants every QSO made from within a 50-mile circle, and DXCC and WAZ
//     from within one DXCC entity. Limit the count to the right station
//     callsigns if you have operated from elsewhere. QSOs logged without a
//     station callsign are then left out.
//   - CQ accepts an eQSL for WAZ only from an Authenticity Guaranteed member,
//     but every eQSL counts here.
//   - CQ gives RTTY its own WAZ, apart from the other digital modes, while
//     Digital here is all of them.
//   - Goals are for all bands. Some single-band awards start lower, such as
//     30 zones for WAZ on 160m and 25 on 6m.
//   - Start dates, such as 1975 for CW DXCC, are not checked, nor is whether
//     the other station was on land, or on the same band and mode as you.
package awards
