package main

import (
	// "errors"
	"fmt"
	"os"
	"prettifier/converter"
	"prettifier/handler"
	"strings"
)

func run(args []string) int {

	fmt.Print("\033[H\033[2J")

	errFlag := false

	if len(args) == 1 && strings.TrimSpace(args[0]) == "-h" {
		handler.Help(1)
		return 0
	}
	handler.ProgressDisplay(0, 14, errFlag)

	if len(args) != 3 {
		errFlag = true
		handler.ProgressDisplay(14, 15, errFlag)
		handler.Help(2)
		return 1
	}

	inputFile := strings.TrimSpace(args[0])
	outputFile := strings.TrimSpace(args[1])
	airportFile := strings.TrimSpace(args[2])

	inputString, err := handler.InputFile(inputFile)
	if err != nil {
		return 1
	}

	handler.ProgressDisplay(30, 46, errFlag)

	if isNotFileExist(airportFile) {
		errFlag = true
		handler.ProgressDisplay(46, 47, errFlag)
		handler.Error(3)
		return 1
	}

	handler.ProgressDisplay(46, 62, errFlag)

	airportInfoMap, err := converter.AirportMap(airportFile)
	if err != nil {
		errFlag = true
		handler.ProgressDisplay(62, 63, errFlag)
		handler.Error(2)
		return 1
	}

	outputString := converter.ExtraLine(inputString)
	outputString = converter.DateTime(outputString)
	outputString = converter.Location(outputString, airportInfoMap)

	err = handler.OutputFile(outputFile, outputString)
	if err != nil {
		return 1
	}

	handler.ProgressDisplay(78, 100, errFlag)

	fmt.Println(outputString)

	return 0
}

func isNotFileExist(filePath string) bool {
	_, error := os.Stat(filePath)

	return error != nil
}
