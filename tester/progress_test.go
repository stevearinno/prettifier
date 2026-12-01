package tester

import (
	"io"
	"os"
	"prettifier/handler"
	"strings"
	"testing"
)

func TestProgressDisplay(t *testing.T) {
	testCases := []struct {
		name          string
		startJob      int
		endJob        int
		errFlag       bool
		wantSubStr    []string
		notWantSubStr []string
		wantEmpty     bool
	}{
		{
			name:          "Normal progress bar",
			startJob:      1,
			endJob:        2,
			errFlag:       false,
			wantSubStr:    []string{"Progress", "Complete", "🛩️"},
			notWantSubStr: []string{"💥"},
		},
		{
			name:          "Error flag shows crash icon and newline",
			startJob:      1,
			endJob:        2,
			errFlag:       true,
			wantSubStr:    []string{"Progress", "Complete", "💥", "\n"},
			notWantSubStr: []string{"🛩️"},
		},
		{
			name:          "Reverse startJob and endJob",
			startJob:      2,
			endJob:        1,
			errFlag:       false,
			wantSubStr:    []string{"Progress", "Complete", "🛩️"},
			notWantSubStr: []string{"💥"},
		},
		{
			name:      "Equal startJob and endJob",
			startJob:  5,
			endJob:    5,
			errFlag:   false,
			wantEmpty: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("failed creating the pipe: %v", err)
			}

			os.Stdout = w
			handler.ProgressDisplay(tc.startJob, tc.endJob, tc.errFlag)
			if err := w.Close(); err != nil {
				t.Fatalf("failed closing the write end of the pipe: %v", err)
			}

			outBytes, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("failed reading the output of Stdout: %v", err)
			}
			if err := r.Close(); err != nil {
				t.Fatalf("failed closing the read end of the pipe: %v", err)
			}

			got := string(outBytes)

			if tc.wantEmpty {
				if got != "" {
					t.Errorf("ProgressDisplay(%d, %d, %v) = %q, want empty output", tc.startJob, tc.endJob, tc.errFlag, got)
				}
				return
			}

			for _, want := range tc.wantSubStr {
				if !strings.Contains(got, want) {
					t.Errorf("ProgressDisplay(%d, %d, %v) output %q missing %q", tc.startJob, tc.endJob, tc.errFlag, got, want)
				}
			}

			for _, notWant := range tc.notWantSubStr {
				if strings.Contains(got, notWant) {
					t.Errorf("ProgressDisplay(%d, %d, %v) output %q unexpectedly contains %q", tc.startJob, tc.endJob, tc.errFlag, got, notWant)
				}
			}
		})
	}
}
