// Package awards tells what a QSO would add toward operating awards.
//
// It covers ARRL's DXCC: CheckDXCC reports whether a QSO with a DXCC
// entity, on a band and in a mode, would be an all-time new entity, or new
// for the entity on the band or in the mode's class (phone, CW or
// digital). It reads the logbook through logbook.Store.Slots, which sums
// up the entity's QSOs by band, mode and confirmation in one query.
//
// Award totals are left to LoTW, which keeps the official count.
package awards
