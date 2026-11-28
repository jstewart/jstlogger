package lotw

import (
	"slices"
	"strconv"
	"strings"
)

// StationData describes our station for a QSO: the location details that
// LoTW records in a tSTATION record. Two QSOs with equal StationData share
// one tSTATION record in a file.
type StationData struct {
	// Call is the station callsign. It is used to select a certificate;
	// the tSTATION record uses the certificate callsign.
	Call string
	// DXCC is the DXCC entity of the station, 0 if unknown. It is used to
	// select a certificate; the tSTATION record uses the certificate
	// entity.
	DXCC int
	// Grid is the Maidenhead locator. Only the first 6 characters are
	// sent, or the first 4 when there are fewer than 6.
	Grid string
	// CQZ is the CQ zone, 0 if unknown.
	CQZ int
	// ITUZ is the ITU zone, 0 if unknown.
	ITUZ int
	// IOTA is the IOTA reference, such as "NA-001".
	IOTA string
	// State is the state, province, prefecture or oblast code.
	State string
	// County is the county or municipality. An ADIF style "XX," state
	// prefix, as in "OR,Deschutes", is removed.
	County string
}

// field is one name and value in a GABBI record.
type field struct {
	name  string
	value string
}

// Entity groups whose tSTATION records carry location fields.
var (
	usEntities = []int{6, 110, 291}
	fiEntities = []int{5, 224}
	ruEntities = []int{15, 54, 61, 125, 151}
)

// caProvinces maps ADIF Canadian province codes to the older codes LoTW
// uses.
var caProvinces = map[string]string{"QC": "PQ", "NL": "NF"}

// ruOblasts maps ADIF Russian oblast codes to the codes LoTW uses.
var ruOblasts = map[string]string{"YR": "JA", "YN": "JN"}

// stationFields returns the tSTATION fields for s, other than CALL and
// DXCC, in record order. certDXCC chooses which location fields apply.
// Empty values are left out.
func stationFields(s StationData, certDXCC int) []field {
	var out []field
	add := func(name, value string) {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, field{name, value})
		}
	}
	addInt := func(name string, v int) {
		if v > 0 {
			add(name, strconv.Itoa(v))
		}
	}
	add("GRIDSQUARE", lotwGrid(s.Grid))
	addInt("ITUZ", s.ITUZ)
	addInt("CQZ", s.CQZ)
	add("IOTA", strings.ToUpper(s.IOTA))

	state := strings.ToUpper(strings.TrimSpace(s.State))
	county := strings.TrimSpace(s.County)
	switch {
	case slices.Contains(usEntities, certDXCC):
		add("US_STATE", state)
		add("US_COUNTY", stripStatePrefix(county))
	case certDXCC == 1:
		add("CA_PROVINCE", mapCode(caProvinces, state))
	case certDXCC == 150:
		add("AU_STATE", state)
	case certDXCC == 318:
		add("CN_PROVINCE", state)
	case slices.Contains(fiEntities, certDXCC):
		add("FI_KUNTA", county)
	case certDXCC == 339:
		add("JA_PREFECTURE", state)
		add("JA_CITY_GUN_KU", county)
	case slices.Contains(ruEntities, certDXCC):
		add("RU_OBLAST", mapCode(ruOblasts, state))
	}
	return out
}

// mapCode returns m[code] when present, and code otherwise.
func mapCode(m map[string]string, code string) string {
	if v, ok := m[code]; ok {
		return v
	}
	return code
}

// lotwGrid returns grid upper-cased and cut to 6 or 4 characters, or ""
// when it is shorter than 4.
func lotwGrid(grid string) string {
	grid = strings.ToUpper(strings.TrimSpace(grid))
	switch {
	case len(grid) >= 6:
		return grid[:6]
	case len(grid) >= 4:
		return grid[:4]
	default:
		return ""
	}
}

// stripStatePrefix removes a two-letter "XX," state prefix from an ADIF
// county.
func stripStatePrefix(county string) string {
	if len(county) > 3 && county[2] == ',' && isLetter(county[0]) && isLetter(county[1]) {
		return strings.TrimSpace(county[3:])
	}
	return county
}

// isLetter reports whether b is an ASCII letter.
func isLetter(b byte) bool {
	return ('A' <= b && b <= 'Z') || ('a' <= b && b <= 'z')
}
