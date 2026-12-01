package tester

import (
	"io"
	"os"
	"prettifier/handler"
	"testing"
)

func TestError(t *testing.T) {

	testCases := []struct {
		name  string
		argNo int
		want  string
	}{
		{
			name:  "Code 1 - Input not found",
			argNo: 1,
			want:  "Input not found.\n",
		},
		{
			name:  "Code 2 - Airport lookup malformed",
			argNo: 2,
			want:  "Airport lookup malformed.\n",
		},
		{
			name:  "Code 3 - Airport file not found",
			argNo: 3,
			want:  "Airport file not found.\n",
		},
		{
			name:  "Code 4 - Error in writing to output file",
			argNo: 4,
			want:  "Error in writing to output file.\n",
		},
		{
			name:  "Code 5 - Error in reading input file",
			argNo: 5,
			want:  "Error in reading input file.\n",
		},
		{
			name:  "Default - Unknown error code",
			argNo: 99,
			want:  "error code not available\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("failed creating pipe: %v", err)
			}

			os.Stderr = w
			handler.Error(tc.argNo)
			if err := w.Close(); err != nil {
				t.Fatalf("failed closing the write end of the pipe: %v", err)
			}

			outBytes, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("failed reading captured stderr: %v", err)
			}
			if err := r.Close(); err != nil {
				t.Fatalf("failed closing the read end of the pipe: %v", err)
			}

			got := string(outBytes)

			if got != tc.want {
				t.Errorf("Error(%v) = %v, want %v", tc.argNo, got, tc.want)
			}

		})
	}

}
