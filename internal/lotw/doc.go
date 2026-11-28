// Package lotw talks to ARRL Logbook of The World (LoTW). It keeps a local
// copy of the LoTW user activity feed, and it uploads QSOs to LoTW and
// downloads their confirmations.
//
// # Activity feed
//
// The package answers whether, and how recently, a callsign has uploaded
// to LoTW. The feed is a CSV file published by the ARRL at DefaultURL, one
// row per callsign in the form CALL,YYYY-MM-DD,HH:MM:SS, giving the UTC
// time of that callsign's most recent upload. A Syncer downloads it, using
// conditional requests so an unchanged feed is not downloaded again, and a
// Store keeps it in the lotw_user and lotw_sync tables of the logbook
// database, created by the logbook's migrations.
//
// # QSO sync
//
// LoTW accepts QSOs signed with a callsign certificate that the ARRL
// issues through TQSL. LoadCerts loads such certificates from .p12 files
// exported from TQSL without a password, and SelectCert picks the one that
// may sign a given QSO. BuildTQ8 builds a signed, gzipped TQ8 file of
// Contacts in the GABBI format that TQSL writes, and an Uploader posts it
// to LoTW. LoTW only queues an accepted file, so its QSOs appear in LoTW
// some time later.
//
// A ReportClient downloads the LoTW report of confirmed QSOs, and Match
// finds the logged QSO that each confirmation belongs to. LoTWMode and
// ModeGroup map ADIF modes to the mode names and groups LoTW uses, since
// LoTW confirms a QSO when both sides logged modes in the same group.
package lotw
