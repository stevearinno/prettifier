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

	if len(args) == 1 && strings.TrimSpace(args[0]) == "-h" {
		handler.Help(1)
		return 0
	}

	if len(args) != 3 {
		handler.Help(2)
		return 1
	}

	inputFile := strings.TrimSpace(args[0])
	outputFile := strings.TrimSpace(args[1])
	airportFile := strings.TrimSpace(args[2])

	if isNotFileExist(airportFile) {
		handler.Error(4)
		return 1
	}

	airportInfoMap, err := converter.AirportMap(airportFile)
	if err != nil {
		handler.Error(3)
		return 1
	}

	inputString, err := handler.InputFile(inputFile)
	if err != nil {
		return 1
	}

	outputString := converter.ExtraLine(inputString)
	outputString = converter.DateTime(outputString)
	outputString = converter.Location(outputString, airportInfoMap)

	err = handler.OutputFile(outputFile, outputString)
	if err != nil {
		return 1
	}

	handler.ProgressDisplay()
	

	fmt.Println(outputString)

	return 0
}

func isNotFileExist(filePath string) bool {
	_, error := os.Stat(filePath)

	return error != nil
}
