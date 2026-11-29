package main

import (
	"io"
	"os"
)

func readInputString(inputFile string) (string, error) {

	var inputStr string

	inFile, err := os.Open(inputFile)
	if err != nil {
		printError(1)
		return inputStr, err
	}
	defer inFile.Close()

	inputByte, err := io.ReadAll(inFile)

	if err != nil {
		printError(8)
		return inputStr, err
	}

	inputStr = string(inputByte)
	return inputStr, err

}
