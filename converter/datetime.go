/*
Package converter implements conversion of:
1. date/time (from ISO 8601 to human readable format)
2. airport codes to either airport name or municipality
3. redundant blank lines to one blank line
4. csv file of airport information/data to map data structure
*/
package converter

import (
	"regexp"
	"strings"
	"time"
)

// dateTimeInFmt is the date and time input format used to identify the desired format.
var dateTimeInFmt = regexp.MustCompile(`(D|T12|T24)\((\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?:Z|[+-]\d{2}:[0-5]\d))\)`)

const (
	colorReset   = "\033[0m"
	colorAirport = "\033[36;1m"
	colorCity    = "\033[32;1m"
	colorDate    = "\033[34m"
	colorTime    = "\033[33m"
	colorZone    = "\033[35m"
	colorInvalid = "\033[31;9m"
)

// inputLayout is the standard layout to be recognized by the time standard function.
const inputLayout = "2006-01-02T15:04Z07:00"

// Converts the date and time format from ISO 8601 to human readable format.
// It support D (dates), T12 and T24 for 12h- and 24h- format.
// It returns the user-friendly dates and time formats.
func DateTime(text string) string {

	dateTimeList := dateTimeInFmt.FindAllString(text, -1)

	for _, val := range dateTimeList {
		dateTime := dateTimeFormatter(val)
		text = strings.ReplaceAll(text, val, dateTime)

	}

	return text
}

func dateTimeFormatter(s string) string {

	formatsMap := map[string]string{
		"D":   "02 Jan 2006",
		"T12": "03:04PM",
		"T24": "15:04",
	}

	dateTimeFields := dateTimeInFmt.FindStringSubmatch(s)

	if len(dateTimeFields) != 3 {
		return colorInvalid + s + colorReset
	}

	indicator := dateTimeFields[1]
	dateTime := dateTimeFields[2]

	layout, ok := formatsMap[indicator]
	if !ok {
		return colorInvalid + s + colorReset
	}

	parsedTime, err := time.Parse(inputLayout, dateTime)

	if err != nil {
		return colorInvalid + s + colorReset
	}

	if indicator == "D" {
		return colorDate + parsedTime.Format(layout) + colorReset
	}

	time := parsedTime.Format(layout)
	timeZone := parsedTime.Format("-07:00")

	// how about if the format is wrong?
	return colorTime + time + colorReset + colorZone + " (" + timeZone + ")" + colorReset

}
