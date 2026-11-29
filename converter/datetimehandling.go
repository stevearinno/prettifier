package converter

import (
	"regexp"
	"strings"
	"time"
)

var dateTimeInFmt = regexp.MustCompile(`(D|T12|T24)\((\d.*)\)`)

const inputLayout = "2006-01-02T15:04Z07:00"

// Converts the date and time format from ISO 8601 to human readable format.
// It support D (dates), T12 and T24 for 12h- and 24h- format.
// It returns the user-friendly dates and time formats.
func DateTime(input string) string {

	dateTimeList := dateTimeInFmt.FindAllString(input, -1)

	for _, val := range dateTimeList {
		dateTime := dateTimeFormatter(val)
		input = strings.ReplaceAll(input, val, dateTime)

	}

	return input
}

func dateTimeFormatter(input string) string {

	formatsMap := map[string]string{
		"D":   "02 Jan 2006",
		"T12": "03:04PM",
		"T24": "15:04",
	}

	dateTimeFields := dateTimeInFmt.FindStringSubmatch(input)

	if len(dateTimeFields) != 3 {
		return input
	}

	indicator := dateTimeFields[1]
	dateTime := dateTimeFields[2]

	layout, ok := formatsMap[indicator]
	if !ok {
		return input
	}

	parsedTime, err := time.Parse(inputLayout, dateTime)

	if err != nil {
		return input
	}

	if indicator == "D" {
		return parsedTime.Format(layout)
	}

	time := parsedTime.Format(layout)
	timeZone := parsedTime.Format("-07:00")

	// how about if the format is wrong?
	return time + " (" + timeZone + ")"

}
