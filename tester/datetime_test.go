package tester 

import (
	"testing"
	"prettifier/converter"
)

func TestDateTime (t *testing.T) {

	testCases := []struct{
		name string
		input string
		want string
	} {
		{
			name : "normal date",
			input  : "D(2022-05-09T08:07Z)",
			want : "\033[34m09 May 2022\033[0m",
		},
		{
			name : "invalid date",
			input  : "D(2022-02-30T03:30+11:00)",
			want : "\033[31;9mD(2022-02-30T03:30+11:00)\033[0m",
		},
		{
			name : "invalid month",
			input  : "D(2022-13-01T03:30+11:00)",
			want : "\033[31;9mD(2022-13-01T03:30+11:00)\033[0m",
		},
		{
			name : "invalid year 1",
			input  : "D(0002-13-01T03:30+11:00)",
			want : "\033[31;9mD(0002-13-01T03:30+11:00)\033[0m",
		},
		{
			name : "invalid year 2",
			input  : "D(0000-13-01T03:30+11:00)",
			want : "\033[31;9mD(0000-13-01T03:30+11:00)\033[0m",
		},
		{
			name : "12h negative offset",
			input  : "T12(2024-07-23T15:29-11:00)",
			want : "\033[33m03:29PM\033[0m\033[35m (-11:00)\033[0m",
		},
		{
			name : "12h positive offset",
			input  : "T12(2024-07-23T15:29-13:30)",
			want : "\033[33m03:29PM\033[0m\033[35m (-13:30)\033[0m",
		},
		{
			name : "12h zulu",
			input  : "T12(2029-09-04T03:09Z)",
			want : "\033[33m03:09AM\033[0m\033[35m (+00:00)\033[0m",
		},
		{
			name : "24h negative offset",
			input  : "T24(2024-07-23T15:29-11:00)",
			want : "\033[33m15:29\033[0m\033[35m (-11:00)\033[0m",
		},
		{
			name : "24h positive offset",
			input  : "T24(2032-07-17T04:08+13:00)",
			want : "\033[33m04:08\033[0m\033[35m (+13:00)\033[0m",
		},
		{
			name : "24h positive zulu",
			input  : "T24(2084-04-13T17:54Z)",
			want : "\033[33m17:54\033[0m\033[35m (+00:00)\033[0m",
		},
		{
			name : "invalid date",
			input  : "D(2022-02-30T08:07Z)",
			want : "\033[31;9mD(2022-02-30T08:07Z)\033[0m",
		},
		{
			name : "invalid 12h (1)",
			input  : "T12(2084-04-13T26:26+13:00)",
			want : "\033[31;9mT12(2084-04-13T26:26+13:00)\033[0m",
		},
		{
			name : "invalid 12h (2)",
			input  : "T12(2007-04-05T12:30-2:00)",
			want : "\033[31;9mT12(2007-04-05T12:30-2:00)\033[0m",
		},
		{
			name : "invalid 24h",
			input  : "T24(2084-04-13T25:25Z)",
			want : "\033[31;9mT24(2084-04-13T25:25Z)\033[0m",
		},
		{
			name : "invalid offside",
			input  : "T24(2084-04-13T26:26+99:00)",
			want : "\033[31;9mT24(2084-04-13T26:26+99:00)\033[0m",
		},
		{
			name : "invalid indicator 1",
			input  : "T13(2007-04-05T12:30-02:00)",
			want : "T13(2007-04-05T12:30-02:00)",
		},
		{
			name : "invalid indicator 2",
			input  : "T20(2007-03-05T12:30-03:34)",
			want : "T20(2007-03-05T12:30-03:34)",
		},

	}

	for _, val := range testCases {
		got := converter.DateTime(val.input)
		want := val.want

		if got != want {
			t.Errorf("DateTime(%q) = %q, want = %q.", val.input, got, val.want)
		}
	}

}