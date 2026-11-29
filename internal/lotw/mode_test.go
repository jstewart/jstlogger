package lotw

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoTWMode(t *testing.T) {
	tests := []struct {
		mode, submode, want string
	}{
		{"SSB", "", "SSB"},
		{"SSB", "USB", "SSB"},
		{"SSB", "LSB", "SSB"},
		{"USB", "", "SSB"},
		{"lsb", "", "SSB"},
		{"FT8", "", "FT8"},
		{"MFSK", "FT4", "FT4"},
		{"mfsk", "ft4", "FT4"},
		{"MFSK", "JS8", "DATA"},
		{"MFSK", "", "DATA"},
		{"MFSK", "MFSK16", "MFSK16"},
		{"PSK", "PSK31", "PSK31"},
		{"PSK", "", "DATA"},
		{"CW", "", "CW"},
		{"CW", "PCW", "CW"},
		{"RTTY", "", "RTTY"},
		{"RTTY", "ASCI", "RTTY"},
		{"AM", "", "AM"},
		{"FM", "", "FM"},
		{"SSTV", "", "SSTV"},
		{"PKT", "", "PACKET"},
		{"PACKET", "", "PACKET"},
		{"JT65", "JT65B", "JT65"},
		{"DIGITALVOICE", "DMR", "DIGITALVOICE"},
		{"DIGITALVOICE", "FREEDV", "DIGITALVOICE"},
		{"OLIVIA", "OLIVIA 8/250", "OLIVIA"},
		{"VARA", "", "DATA"},
		{"FAX", "", "FAX"},
		{"WEFAX", "", "DATA"},
		{" FT8 ", "", "FT8"},
		{"", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.mode+"/"+tt.submode, func(t *testing.T) {
			assert.Equal(t, tt.want, LoTWMode(tt.mode, tt.submode))
		})
	}
}

func TestModeGroup(t *testing.T) {
	tests := map[string]string{
		"SSB":          "PHONE",
		"AM":           "PHONE",
		"FM":           "PHONE",
		"PHONE":        "PHONE",
		"DIGITALVOICE": "PHONE",
		"CW":           "CW",
		"SSTV":         "IMAGE",
		"FAX":          "IMAGE",
		"IMAGE":        "IMAGE",
		"FT8":          "DATA",
		"FT4":          "DATA",
		"RTTY":         "DATA",
		"PACKET":       "DATA",
		"DATA":         "DATA",
		"ft8":          "DATA",
		"USB":          "PHONE",
		"VARA":         "DATA",
		"":             "",
	}
	for mode, want := range tests {
		assert.Equal(t, want, ModeGroup(mode), mode)
	}
}
