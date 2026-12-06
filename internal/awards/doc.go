// Package awards works out progress toward operating awards from the
// logbook: which award credits have been worked, and which confirmed.
//
// It starts with ARRL's DXCC. An entity counts as worked with any QSO
// that has its DXCC entity code, and as confirmed with a QSO that has a
// QSL received through LoTW or by paper card, the confirmations ARRL
// accepts; eQSL does not count. Progress is kept overall (mixed), for each
// mode class (phone, CW and digital) and for each band. Deleted entities
// are listed, as QSOs made while they were current still count for them,
// but they do not count toward the current totals.
//
// The package reads the logbook through logbook.Store.Slots, which sums
// QSOs up by entity, band, mode and confirmation, so a summary costs one
// query. Other awards that count something a slot holds, such as CQ zones
// or US states for WAZ and WAS, fit the same pattern: a slot gains the
// field, and the award gets a type like DXCC.
package awards
