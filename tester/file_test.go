package tester

import (
	"os"
	"path/filepath"
	"prettifier/handler"
	"testing"
)

func TestInputFile(t *testing.T) {

	testCases := []struct {
		name      string
		fileName  string
		inputData string
		wantData  string
		wantErr   bool
	}{
		{
			name: "Valid text file",
			inputData: "Departure: #LAX\n" +
				"Departure date: 05 Apr 2007\n",
			wantData: "Departure: #LAX\n" +
				"Departure date: 05 Apr 2007\n",
			wantErr: false,
		},
		{
			name:      "Empty file",
			inputData: "",
			wantData:  "",
			wantErr:   false,
		},
		{
			name:     "Missing file",
			fileName: "nonexist_file.txt",
			wantData: "",
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var path string
			dir := t.TempDir()

			if tc.fileName != "" {
				path = filepath.Join(dir, tc.fileName)
			} else {
				path = filepath.Join(dir, "input.txt")
				if err := os.WriteFile(path, []byte(tc.inputData), 0644); err != nil {
					t.Fatalf("failed writing to file: %v", err)
				}
			}

			got, err := handler.InputFile(path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("InputFile() error = %v, want %v", err, tc.wantErr)
			}

			if got != tc.wantData {
				t.Errorf("InputFile() = %v, want %v", got, tc.wantData)
			}
		})
	}
}

func TestOuputFile(t *testing.T) {

	testCases := []struct {
		name      string
		input     string
		fileName  string
		badDir    bool
		wantBytes string
		wantErr   bool
	}{
		{
			name:      "Plain text",
			input:     "Flight: #LAX\nDeparture: 10:00\n",
			fileName:  "output.txt",
			badDir:    false,
			wantBytes: "Flight: #LAX\nDeparture: 10:00\n",
			wantErr:   false,
		},
		{
			name:      "Colored text",
			input:     "Flight: \033[32mLos Angeles\033[0m\n",
			fileName:  "colored.txt",
			badDir:    false,
			wantBytes: "Flight: Los Angeles\n",
			wantErr:   false,
		},
		{
			name:      "Empty input",
			input:     "",
			fileName:  "empty.txt",
			badDir:    false,
			wantBytes: "",
			wantErr:   false,
		},
		{
			name:     "Nonexist directory case",
			input:    "Flight: #LAX\nDeparture: 10:00\n",
			fileName: "output_err.txt",
			badDir:   true,
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var path string
			dir := t.TempDir()

			if tc.badDir {
				path = filepath.Join(dir, "nonExistDir", tc.fileName)
			} else {
				path = filepath.Join(dir, tc.fileName)
			}

			err := handler.OutputFile(path, tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("OutputFile() error = %v, want %v", err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			gotBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed reading output file: %v", err)
			}

			if string(gotBytes) != tc.wantBytes {
				t.Errorf("OuputFile() text = %v, want %v", string(gotBytes), tc.wantBytes)
			}
		})
	}
}
