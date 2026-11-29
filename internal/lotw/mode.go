package lotw

import "strings"

// Mode groups. LoTW confirms a QSO when both sides logged the same band and
// modes from the same group, and these names are also LoTW modes in their
// own right.
const (
	GroupCW    = "CW"
	GroupPhone = "PHONE"
	GroupData  = "DATA"
	GroupImage = "IMAGE"
)

// lotwModes maps each mode that LoTW accepts, as listed in the TQSL
// configuration, to its mode group.
var lotwModes = map[string]string{
	"AM": GroupPhone, "C4FM": GroupPhone, "DIGITALVOICE": GroupPhone, "DSTAR": GroupPhone,
	"FM": GroupPhone, "PHONE": GroupPhone, "SSB": GroupPhone,

	"CW": GroupCW,

	"ATV": GroupImage, "FAX": GroupImage, "IMAGE": GroupImage, "SSTV": GroupImage,

	"DATA": GroupData, "ARDOP": GroupData, "CHIP": GroupData, "CLO": GroupData,
	"CONTESTI": GroupData, "DOMINO": GroupData, "FSK441": GroupData, "FST4": GroupData,
	"FST4W": GroupData, "FT4": GroupData, "FT8": GroupData, "HELL": GroupData,
	"ISCAT": GroupData, "JT4": GroupData, "JT44": GroupData, "JT65": GroupData,
	"JT6M": GroupData, "JT9": GroupData, "MFSK16": GroupData, "MFSK8": GroupData,
	"MINIRTTY": GroupData, "MSK144": GroupData, "MT63": GroupData, "OLIVIA": GroupData,
	"OPERA": GroupData, "PACKET": GroupData, "PACTOR": GroupData, "PAX": GroupData,
	"PSK10": GroupData, "PSK125": GroupData, "PSK2K": GroupData, "PSK31": GroupData,
	"PSK63": GroupData, "PSK63F": GroupData, "PSKAM": GroupData, "PSKFEC31": GroupData,
	"Q15": GroupData, "Q65": GroupData, "QRA64": GroupData, "ROS": GroupData,
	"RTTY": GroupData, "RTTYM": GroupData, "T10": GroupData, "THOR": GroupData,
	"THROB": GroupData, "VOI": GroupData, "WINMOR": GroupData, "WSPR": GroupData,
}

// modeAliases maps ADIF modes and submodes whose LoTW name differs from
// their own name, following the adifmap in the TQSL configuration.
var modeAliases = map[string]string{
	"USB": "SSB",
	"LSB": "SSB",
	"PKT": "PACKET",
}

// adifGroups gives the group of an ADIF mode that LoTW does not list. Any
// other unlisted mode is in the DATA group.
var adifGroups = map[string]string{
	"CW":           GroupCW,
	"PCW":          GroupCW,
	"SSB":          GroupPhone,
	"USB":          GroupPhone,
	"LSB":          GroupPhone,
	"AM":           GroupPhone,
	"FM":           GroupPhone,
	"DIGITALVOICE": GroupPhone,
	"C4FM":         GroupPhone,
	"DSTAR":        GroupPhone,
	"DMR":          GroupPhone,
	"FREEDV":       GroupPhone,
	"M17":          GroupPhone,
	"SSTV":         GroupImage,
	"FAX":          GroupImage,
	"ATV":          GroupImage,
}

// lookupMode returns the LoTW name of a single ADIF mode or submode, and
// false when LoTW does not know it.
func lookupMode(name string) (string, bool) {
	if alias, ok := modeAliases[name]; ok {
		return alias, true
	}
	if _, ok := lotwModes[name]; ok {
		return name, true
	}
	return "", false
}

// LoTWMode returns the LoTW mode name for an ADIF mode and submode. Like
// TQSL, it tries the submode first and then the mode. A pair that LoTW
// does not know maps to its mode group, so JS8 under MFSK becomes DATA. An
// empty mode returns "".
func LoTWMode(mode, submode string) string {
	mode = strings.ToUpper(strings.TrimSpace(mode))
	submode = strings.ToUpper(strings.TrimSpace(submode))
	if mode == "" {
		return ""
	}
	if submode != "" {
		if m, ok := lookupMode(submode); ok {
			return m
		}
	}
	if m, ok := lookupMode(mode); ok {
		return m
	}
	if g, ok := adifGroups[mode]; ok {
		return g
	}
	return GroupData
}

// ModeGroup returns the group (CW, PHONE, DATA or IMAGE) of a LoTW mode. A
// name that is not a LoTW mode is first mapped with LoTWMode. An empty mode
// returns "".
func ModeGroup(lotwMode string) string {
	return lotwModes[LoTWMode(lotwMode, "")]
}
