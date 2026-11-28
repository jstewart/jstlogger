package lotw

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStationFields(t *testing.T) {
	full := StationData{Grid: "fn31pr12", CQZ: 5, ITUZ: 8, IOTA: "na-001", State: "or", County: "OR,Deschutes"}
	tests := []struct {
		name    string
		station StationData
		dxcc    int
		want    []field
	}{
		{"us", full, 291, []field{
			{"GRIDSQUARE", "FN31PR"}, {"ITUZ", "8"}, {"CQZ", "5"}, {"IOTA", "NA-001"},
			{"US_STATE", "OR"}, {"US_COUNTY", "Deschutes"},
		}},
		{"alaska", StationData{State: "AK", County: "Anchorage"}, 6, []field{{"US_STATE", "AK"}, {"US_COUNTY", "Anchorage"}}},
		{"hawaii", StationData{State: "HI"}, 110, []field{{"US_STATE", "HI"}}},
		{"canada quebec", StationData{State: "QC", County: "x"}, 1, []field{{"CA_PROVINCE", "PQ"}}},
		{"canada newfoundland", StationData{State: "NL"}, 1, []field{{"CA_PROVINCE", "NF"}}},
		{"canada ontario", StationData{State: "on"}, 1, []field{{"CA_PROVINCE", "ON"}}},
		{"australia", StationData{State: "NSW"}, 150, []field{{"AU_STATE", "NSW"}}},
		{"china", StationData{State: "BJ"}, 318, []field{{"CN_PROVINCE", "BJ"}}},
		{"finland", StationData{County: "Espoo"}, 224, []field{{"FI_KUNTA", "Espoo"}}},
		{"aland", StationData{County: "Mariehamn"}, 5, []field{{"FI_KUNTA", "Mariehamn"}}},
		{"japan", StationData{State: "13", County: "100101"}, 339, []field{{"JA_PREFECTURE", "13"}, {"JA_CITY_GUN_KU", "100101"}}},
		{"russia mapped", StationData{State: "YR"}, 54, []field{{"RU_OBLAST", "JA"}}},
		{"russia mapped yn", StationData{State: "YN"}, 15, []field{{"RU_OBLAST", "JN"}}},
		{"russia plain", StationData{State: "MA"}, 151, []field{{"RU_OBLAST", "MA"}}},
		{"other entity", full, 230, []field{{"GRIDSQUARE", "FN31PR"}, {"ITUZ", "8"}, {"CQZ", "5"}, {"IOTA", "NA-001"}}},
		{"four char grid", StationData{Grid: "FN31p"}, 230, []field{{"GRIDSQUARE", "FN31"}}},
		{"short grid dropped", StationData{Grid: "FN"}, 230, nil},
		{"county with long prefix kept", StationData{County: "Prince George's"}, 291, []field{{"US_COUNTY", "Prince George's"}}},
		{"empty", StationData{}, 291, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, stationFields(tt.station, tt.dxcc))
		})
	}
}
