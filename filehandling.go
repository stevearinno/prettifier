package main

import (
	"os"
	"bufio"
	"strings"
)

func generateoutput(inputFile, outputFile, airportFile string) int {

	inFile, err := os.Open(inputFile)
	if err != nil {
		printerror(1)
		return 1
	}
	defer inFile.Close()

	outFile, err := os.Create(outputFile)
	if err != nil {
		printerror(5)
		return 1
	}
	defer outFile.Close()

	scanner := bufio.NewScanner(inFile)
	var isBlankBefore bool = false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// skips if the current line is blank and the previous line is also blank
		if len(line) == 0 {
			if isBlankBefore{
				isBlankBefore = false
				continue
			} else {
				isBlankBefore = true
			}
		}

		isAirportTimeRow()	

		// writes to output file
		_, err := outFile.WriteString(line + "\n")
		if err != nil {
			printerror(6)
			return 1
		}
		
	}
	return 0


}

func isAirportTimeRow(line string) bool {
	m := map[string]string{
		"strIATA" := " #",
		"strICAO" := " ##",
		"strDate" := " D(",
		"strTime12" := " T12(",
		"strTime24" := " T24(",
	}
	
	for _, val := range m {
		return strings.Contains(line, val)
	}


}