package main

import (
	"regexp"
	"strings"
)

var extraLineInFmt = regexp.MustCompile(`\n{3,}`)

var extraLineInFmt2 = regexp.MustCompile(`^\n{2}`)

func extraLineConvert(input string) string {
	input = strings.ReplaceAll(input, "\v", "\n")
	input = strings.ReplaceAll(input, "\f", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")

	input = extraLineInFmt.ReplaceAllString(input, "\n\n")
	input = extraLineInFmt2.ReplaceAllString(input, "")

	return input
}
