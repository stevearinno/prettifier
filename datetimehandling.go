package main

import (
	"regexep"
	"strings"
	"time"
)

var dateTimeInFmt = regexp.MustCompile(`(D|T12|T24)\((\d.*)\)`)

func convertDateTime(input string) (string){

	formatsMap := map[string]string {
		"D": "02 Jan 2006",
		"T12": "15:04"
		"T24": "03:04PM"
	}

	dateTimeFields := dateTimeInFmt.FindStringSubMatch(input)

	indicator := dateTimeFields[1]
	dateTime := dateTimeFields[2]

	if indicator == "D" {
		return dateTime.Format(formatsMap[indicator])
	}

	parsedTime := time.Parse("2006-01-02T15:04Z07:00", dateTime)

	time := parsedTime.Format(formatsMap[indicator])
	timeZone := parsedTime.Format("-07:00")

	// how about if the format is wrong?
	return time + " (" + time + timeZone + ")"

}