package handler

import (
	"io"
	"os"
)

var colorFmt = regexp.MustCompile('\\033\[\d{1,2};?\d?m')

func InputFile(inputFile string) (string, error) {

	var inputStr string

	inFile, err := os.Open(inputFile)
	if err != nil {
		Error(1)
		return inputStr, err
	}
	defer inFile.Close()

	inputByte, err := io.ReadAll(inFile)

	if err != nil {
		Error(8)
		return inputStr, err
	}

	inputStr = string(inputByte)
	return inputStr, err

}

func OutputFile(outputFile, input string) error {

	err := os.WriteFile(outputFile, []byte(input), 0644)
	if err != nil {
		Error(5)
		return err
	}
	return err

}
