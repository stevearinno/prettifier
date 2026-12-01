package tester

import (
	"prettifier/converter"
	"testing"
)

func TestLocation(t *testing.T) {

	testMap := map[string]converter.AirportInfo{
		"#CGK": {
			Name:         "Soekarno-Hatta International Airport",
			Municipality: "Jakarta",
			Coordinates:  "106.65599823, -6.1255698204",
		},
		"*#HEL": {
			Name:         "Helsinki Vantaa Airport",
			Municipality: "Helsinki",
			Coordinates:  "24.963300704956, 60.317199707031",
		},
		"##EFTP": {
			Name:         "Tampere-Pirkkala Airport",
			Municipality: "Tampere / Pirkkala",
			Coordinates:  "23.604400634766, 61.414100646973",
		},
		"*##EGCC": {
			Name:         "Manchester Airport",
			Municipality: "Manchester",
			Coordinates:  "-2.2749500274658203, 53.35369873046875",
		},
	}

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "IATA airport",
			input: "#CGK",
			want:  "\x1b[36;1mSoekarno-Hatta International Airport\x1b[0m",
		},
		{
			name:  "IATA municipality",
			input: "*#HEL",
			want:  "\x1b[32;1mHelsinki\x1b[0m",
		},
		{
			name:  "ICAO airport",
			input: "##EFTP",
			want:  "\x1b[36;1mTampere-Pirkkala Airport\x1b[0m",
		},
		{
			name:  "ICAO municipality",
			input: "*##EGCC",
			want:  "\x1b[32;1mManchester\x1b[0m",
		},
		{
			name:  "not exist",
			input: "*##ZZZ",
			want:  "*##ZZZ",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := converter.Location(tc.input, testMap)
			if got != tc.want {
				t.Errorf("Location(%q) = %q, want = %q.", tc.input, got, tc.want)
			}
		})
	}

}
