package awards

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// rules are what an award counts.
type rules struct {
	// name is the award's abbreviation.
	name string
	// goal is how many confirmed items earn the award.
	goal int
	// services are the confirmation services the award accepts.
	services []string
	// noBands are the bands that don't count.
	noBands []string
	// noBandAwards are the bands that count toward the award on all bands,
	// but have no single-band award.
	noBandAwards []string
	// items returns the items to work, in the order to list them.
	items func() []Item
	// key returns the key of the slot's item, or why the slot has none.
	key func(logbook.AwardSlot) (string, Reason)
}

// rulesOf holds the rules of each award, looked up in December 2026:
//
//   - DXCC: https://www.arrl.org/dxcc-rules. Confirmations are cards and LoTW
//     (section I, rule 2); applications must not hold eQSLs (card checking
//     rules). The 60m band doesn't count, nor do repeaters, and satellite
//     QSOs count only for the Satellite DXCC.
//   - WAS: https://www.arrl.org/was. Confirmations are cards and LoTW (rule
//     5), 60m doesn't count (rule 3), nor do repeaters, and satellites have
//     their own award (rule 6). The District of Columbia counts for Maryland
//     (rule 3).
//   - WAZ: satellites have their own award. CQ's site was unreachable, so
//     this follows a copy of its rules from 2004, at
//     https://ybdxc.blogspot.com/2012/04/worked-all-zones-award-rules.html.
//     CQ has accepted eQSL since 2009
//     (http://www.eqsl.cc/qslcard/PR-20090113CQ.cfm) and LoTW since 2018
//     (https://www.arrl.org/news/lotw-support-for-cq-worked-all-zones-waz-award-goes-live).
//     CQ's own page on online confirmations is
//     https://cq-amateur-radio.com/cq_awards/cq_on_line_confirmation/cq_on_line_confirmations.html.
//   - WAC: the IARU rules RAC issues it under, updated 2025-04-06, at
//     https://www.rac.ca/mivahih/2025/04/IARU-WAC.Rules_.en_.pdf; ARRL issues
//     it elsewhere (https://www.arrl.org/wac). Confirmations are cards, LoTW,
//     QRZ.com and eQSLs from Authenticity Guaranteed members. A confirmation
//     doesn't say whether an eQSL came from one, so eQSL is left out. Any band
//     counts, but there is no 60m single-band award. Satellites have their
//     own award, and repeaters don't count. Continents are the DXCC list's
//     (https://www.arrl.org/files/file/DXCC/WAC_Continents.txt), so Hawaii is
//     in Oceania; Antarctica doesn't count.
var rulesOf = map[Award]rules{
	DXCC: {
		name:     "DXCC",
		goal:     100,
		services: []string{logbook.ServiceLoTW, logbook.ServiceCard},
		noBands:  []string{"60m"},
		items:    entities,
		key:      entityKey,
	},
	WAS: {
		name:     "WAS",
		goal:     len(states),
		services: []string{logbook.ServiceLoTW, logbook.ServiceCard},
		noBands:  []string{"60m"},
		items:    func() []Item { return states },
		key:      stateKey,
	},
	WAZ: {
		name:     "WAZ",
		goal:     cqZones,
		services: []string{logbook.ServiceLoTW, logbook.ServiceCard, logbook.ServiceEQSL},
		items:    zones,
		key:      zoneKey,
	},
	WAC: {
		name:         "WAC",
		goal:         len(continents),
		services:     []string{logbook.ServiceLoTW, logbook.ServiceCard},
		noBandAwards: []string{"60m"},
		items:        func() []Item { return continents },
		key:          continentKey,
	},
}

// bandAward reports whether the award has a single-band award for band.
func (r rules) bandAward(band string) bool {
	return !slices.Contains(r.noBandAwards, band)
}

// relayModes are the ADIF propagation modes that go through a satellite,
// repeater or the internet, which none of the awards count.
var relayModes = []string{"SAT", "RPT", "ECH", "IRL", "INTERNET"}

// eligible reports whether the award counts QSOs on the slot's band and with
// its propagation.
func (r rules) eligible(sl logbook.AwardSlot) bool {
	return !slices.Contains(r.noBands, sl.Band) && !slices.Contains(relayModes, sl.PropMode)
}

// confirmed reports whether a service the award accepts confirmed the slot.
func (r rules) confirmed(sl logbook.AwardSlot) bool {
	return slices.ContainsFunc(sl.ConfirmedBy, func(s string) bool { return slices.Contains(r.services, s) })
}

// DXCC entity numbers that make up the 50 states: Alaska and Hawaii are
// entities of their own.
const (
	entityAlaska = 6
	entityHawaii = 110
	entityUS     = 291
)

// entities returns the current DXCC entities, in order of name.
func entities() []Item {
	codes := dxcc.CurrentEntities()
	out := make([]Item, 0, len(codes))
	for _, code := range codes {
		name, _ := dxcc.EntityName(code)
		out = append(out, Item{Key: strconv.Itoa(code), Name: name})
	}
	slices.SortStableFunc(out, func(a, b Item) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// entityKey returns the key of the slot's DXCC entity, current or deleted.
func entityKey(sl logbook.AwardSlot) (string, Reason) {
	if _, ok := dxcc.EntityName(sl.DXCC); !ok {
		return "", NoEntity
	}
	return strconv.Itoa(sl.DXCC), counted
}

// stateKey returns the abbreviation of the slot's US state. Alaska and Hawaii
// are states whatever the QSOs' state says. The state of any other entity but
// the US is a province of another country.
func stateKey(sl logbook.AwardSlot) (string, Reason) {
	switch sl.DXCC {
	case entityAlaska:
		return "AK", counted
	case entityHawaii:
		return "HI", counted
	case entityUS:
	default:
		if _, ok := dxcc.EntityName(sl.DXCC); !ok {
			return "", NoEntity
		}
		return "", irrelevant
	}
	state := sl.State
	if state == "DC" {
		state = "MD"
	}
	if !slices.ContainsFunc(states, func(it Item) bool { return it.Key == state }) {
		return "", NoState
	}
	return state, counted
}

// cqZones is the number of CQ zones, which are numbered from 1.
const cqZones = 40

// zones returns the CQ zones in order.
func zones() []Item {
	out := make([]Item, 0, cqZones)
	for z := 1; z <= cqZones; z++ {
		out = append(out, Item{Key: strconv.Itoa(z), Name: fmt.Sprintf("Zone %d", z)})
	}
	return out
}

// zoneKey returns the key of the slot's CQ zone.
func zoneKey(sl logbook.AwardSlot) (string, Reason) {
	if sl.CQZ < 1 || sl.CQZ > cqZones {
		return "", NoZone
	}
	return strconv.Itoa(sl.CQZ), counted
}

// states are the 50 US states, in order of name.
var states = []Item{
	{"AL", "Alabama"}, {"AK", "Alaska"}, {"AZ", "Arizona"}, {"AR", "Arkansas"},
	{"CA", "California"}, {"CO", "Colorado"}, {"CT", "Connecticut"}, {"DE", "Delaware"},
	{"FL", "Florida"}, {"GA", "Georgia"}, {"HI", "Hawaii"}, {"ID", "Idaho"},
	{"IL", "Illinois"}, {"IN", "Indiana"}, {"IA", "Iowa"}, {"KS", "Kansas"},
	{"KY", "Kentucky"}, {"LA", "Louisiana"}, {"ME", "Maine"}, {"MD", "Maryland"},
	{"MA", "Massachusetts"}, {"MI", "Michigan"}, {"MN", "Minnesota"}, {"MS", "Mississippi"},
	{"MO", "Missouri"}, {"MT", "Montana"}, {"NE", "Nebraska"}, {"NV", "Nevada"},
	{"NH", "New Hampshire"}, {"NJ", "New Jersey"}, {"NM", "New Mexico"}, {"NY", "New York"},
	{"NC", "North Carolina"}, {"ND", "North Dakota"}, {"OH", "Ohio"}, {"OK", "Oklahoma"},
	{"OR", "Oregon"}, {"PA", "Pennsylvania"}, {"RI", "Rhode Island"}, {"SC", "South Carolina"},
	{"SD", "South Dakota"}, {"TN", "Tennessee"}, {"TX", "Texas"}, {"UT", "Utah"},
	{"VT", "Vermont"}, {"VA", "Virginia"}, {"WA", "Washington"}, {"WV", "West Virginia"},
	{"WI", "Wisconsin"}, {"WY", "Wyoming"},
}

// continents are the continents WAC asks for, in order of name.
var continents = []Item{
	{Key: "AF", Name: "Africa"},
	{Key: "AS", Name: "Asia"},
	{Key: "EU", Name: "Europe"},
	{Key: "NA", Name: "North America"},
	{Key: "OC", Name: "Oceania"},
	{Key: "SA", Name: "South America"},
}

// Antarctica's DXCC entity number and continent code.
const (
	entityAntarctica = 13
	antarctica       = "AN"
)

// continentKey returns the code of the slot's continent: the one logged, or
// else its DXCC entity's. Antarctica's QSOs could never count, though the
// country file puts its entity in South America.
func continentKey(sl logbook.AwardSlot) (string, Reason) {
	if sl.DXCC == entityAntarctica {
		return "", irrelevant
	}
	cont := sl.Continent
	if !isContinent(cont) {
		cont, _ = dxcc.Default().EntityContinent(sl.DXCC)
	}
	switch {
	case cont == antarctica:
		return "", irrelevant
	case !isContinent(cont):
		return "", NoContinent
	}
	return cont, counted
}

// isContinent reports whether code is a continent code, Antarctica's too.
func isContinent(code string) bool {
	return code == antarctica || slices.ContainsFunc(continents, func(it Item) bool { return it.Key == code })
}
