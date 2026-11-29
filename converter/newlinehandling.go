package converter

import (
	"regexp"
	"strings"
)

// extraLineInFmt is the format of the forbidden amount of blank lines
// which needs to be reduced.
var extraLineInFmt = regexp.MustCompile(`\n{3,}`)

// extraLineInFmt is the format of the forbidden amount of blank lines
// which appears in the beginning of the text.
var extraLineInFmt2 = regexp.MustCompile(`^\n{2}`)

func ExtraLine(text string) string {
	text = strings.ReplaceAll(text, "\v", "\n")
	text = strings.ReplaceAll(text, "\f", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	text = extraLineInFmt.ReplaceAllString(text, "\n\n")
	text = extraLineInFmt2.ReplaceAllString(text, "")

	return text
}
