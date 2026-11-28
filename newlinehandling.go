package main

import (
	"regexp"
	"strings"
)

var extraLineInFmt = regexp.MustCompile(`\n{3,}`)

func extraLineConvert(input string) string {
	input = strings.ReplaceAll(input, "\v", "\n")
	input = strings.ReplaceAll(input, "\f", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")

	input = extraLineInFmt.ReplaceAllString(input, "\n\n")

	return input
}
