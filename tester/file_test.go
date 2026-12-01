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

}
