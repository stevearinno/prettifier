package main

import (
	// "errors"
	"fmt"
	"os"
	"strings"
)

func run(args []string) int {

	if len(args) == 1 && strings.TrimSpace(args[0]) == "-h" {
		printHelp(1)
		return 0
	}

	if len(args) != 3 {
		printHelp(2)
		return 1
	}

	inputFile := strings.TrimSpace(args[0])
	// outputFile := strings.TrimSpace(args[1])
	airportFile := strings.TrimSpace(args[2])

	// checks if both input file and airport file exist
	// if isNotFileExist(inputFile) {
	// 	printError(1)
	// 	return 1
	// }

	if isNotFileExist(airportFile) {
		printError(4)
		return 1
	}

	airportInfoMap, err := createAirportMap(airportFile)
	if err != nil {
		printError(3)
		return 1
	}

	inputString, err := readInputString(inputFile)
	if err != nil {
		return 1
	}
	inputString = extraLineConvert(inputString)
	inputString = locateDateTime(inputString)
	inputString = locateAirportCode(inputString, airportInfoMap)

	fmt.Println(inputString)

	return 0
}

func printHelp(helpNo int) {
	helpString := "itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv\n"

	switch helpNo {
	case 1: // displays help information, no error
		os.Stdout.WriteString(helpString)
	case 2: // displays help information, error
		os.Stderr.WriteString(helpString)
	}
}

func printError(argNo int) {

	error1 := "Input not found.\n"
	error2 := "Airport lookup not found.\n"
	error3 := "Airport lookup malformed.\n"
	error4 := "Airport file not found.\n"
	error5 := "Output file error.\n"
	error6 := "Error in writing to output file.\n"
	error7 := "Error in reading to csv file.\n"
	error8 := "Error in reading input file.\n"

	var errMessage string

	switch argNo {
	case 1:
		errMessage = error1
	case 2:
		errMessage = error2
	case 3:
		errMessage = error3
	case 4:
		errMessage = error4
	case 5:
		errMessage = error5
	case 6:
		errMessage = error6
	case 7:
		errMessage = error7
	case 8:
		errMessage = error8
	}

	os.Stderr.WriteString(errMessage)
}

func isNotFileExist(filePath string) bool {
	_, error := os.Stat(filePath)

	return error != nil
}
