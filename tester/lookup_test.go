package tester

import (
	"os"
	"path/filepath"
	"prettifier/converter"
	"reflect"
	"testing"
)

func TestAirportMap(t *testing.T) {
	testCases := []struct {
		name    string
		csvData string
		wantMap map[string]converter.AirportInfo
		wantErr bool
	}{
		{
			name: "Valid CSV",
			csvData: "name,iso_country,municipality,icao_code,iata_code,coordinates\n" +
				"Helsinki Vantaa,FI,Helsinki,EFHK,HEL,\"60.3172, 24.9633\"\n",
			wantMap: map[string]converter.AirportInfo{
				"#HEL":    {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
				"##EFHK":  {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
				"*#HEL":   {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
				"*##EFHK": {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
			},
			wantErr: false,
		},
		{
			name: "Scrambled CSV Columns",
			csvData: "municipality,iso_country,name,icao_code,coordinates,iata_code\n" +
				"Helsinki,FI,Helsinki Vantaa,EFHK,\"60.3172, 24.9633\",HEL\n",
			wantMap: map[string]converter.AirportInfo{
				"#HEL":    {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
				"##EFHK":  {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
				"*#HEL":   {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
				"*##EFHK": {Name: "Helsinki Vantaa", Municipality: "Helsinki", Coordinates: "60.3172, 24.9633"},
			},
			wantErr: false,
		},
		{
			name: "Missing Data",
			csvData: "municipality,iso_country,name,icao_code,coordinates,iata_code\n" +
				"Helsinki,FI,,EFHK,\"60.3172, 24.9633\",HEL\n",
			wantErr: true,
		},
		{
			name: "Missing Column",
			csvData: "name,iso_country,municipality\n" +
				"Helsinki Vantaa,FI,Helsinki\n",
			wantErr: true,
		},
		{
			name:    "Empty File",
			csvData: "",
			wantMap: map[string]converter.AirportInfo{},
			wantErr: false,
		},
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed obtaining working directory: %v", err)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "testAirport.csv")

			if err := os.WriteFile(path, []byte(tc.csvData), 0644); err != nil {
				t.Fatalf("failed writing to temp file: %v", err)
			}

			if err := os.Chdir(dir); err != nil {
				t.Fatalf("failed changing directory: %v", err)
			}

			t.Cleanup(func() {
				if err := os.Chdir(origDir); err != nil {
					t.Fatalf("failed changing to original directory: %v", err)
				}
			})

			gotMap, gotErr := converter.AirportMap("testAirport.csv")
			if (gotErr != nil) != tc.wantErr {
				t.Errorf("AirportMap() error = %v, wantErr %v", gotErr, tc.wantErr)
			}

			if !tc.wantErr && !reflect.DeepEqual(gotMap, tc.wantMap) {
				t.Errorf("AirportMap() = %#v, want %#v", gotMap, tc.wantMap)
			}
		})
	}
}
