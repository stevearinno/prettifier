// Package handler handles files, messages (help and error) and progress bar display.
package handler

import (
	"io"
	"os"
	"regexp"
)

// colorFmt is the format for color codes included for the terminal output formatting.
var colorFmt = regexp.MustCompile(`\033\[\d{1,2}(?:;\d{1,2})?m`)

// Reads the content of the input file and return the content as a string.
func InputFile(inputFile string) (string, error) {

	var inputStr string

	ProgressDisplay(15, 30, false)

	inFile, err := os.Open(inputFile)
	if err != nil {
		ProgressDisplay(30, 31, true)
		Error(1)
		return inputStr, err
	}
	defer inFile.Close()

	inputByte, err := io.ReadAll(inFile)

	if err != nil {
		ProgressDisplay(30, 31, true)
		Error(5)
		return inputStr, err
	}

	inputStr = string(inputByte)
	return inputStr, err

}

// Creates an output file and writes the input string to the file.
// It returns the error code.
func OutputFile(outputFile, input string) error {

	input = colorFmt.ReplaceAllLiteralString(input, "")

	ProgressDisplay(63, 78, false)

	err := os.WriteFile(outputFile, []byte(input), 0644)
	if err != nil {
		ProgressDisplay(79, 79, true)
		Error(4)
		return err
	}
	return err

}
