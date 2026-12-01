package tester

import (
	"prettifier/converter"
	"testing"
)

func TestExtraLine(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Vertical tab, Form feed, and Carriage return",
			input: "Line1\vLine2\fLine3\rLine4",
			want:  "Line1\nLine2\nLine3\nLine4",
		},
		{
			name:  "Multiple new lines",
			input: "Line1\n\nLine2\n\n\nLine3\n\n\n\nLine4\n\n\n\n\nLine5",
			want:  "Line1\n\nLine2\n\nLine3\n\nLine4\n\nLine5",
		},
		{
			name:  "Multiple new lines at the beginning",
			input: "\n\n\nLine1",
			want:  "Line1",
		},
		{
			name:  "Mixed case",
			input: "\r\nLine1\f\n\vLine2\n\n\n\nLine3\vLine4\f\r\nLine5",
			want:  "Line1\n\nLine2\n\nLine3\nLine4\n\nLine5",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := converter.ExtraLine(tc.input)
			if got != tc.want {
				t.Errorf("ExtraLine(%q) = %q, want = %q", tc.input, got, tc.want)
			}
		})
	}
}
