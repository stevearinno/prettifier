package main

import (
	"regexp"
	"strings"
)

var aiportInFmt = regexp.MustCompile(`\*?#[A-Za-z0-9]{3}\b|\*?##[A-Za-z0-9]{4}\b`)

func locateAirportCode(input string, airportInfoMap map[string]AirportInfo) string {
	codeList := aiportInFmt.FindAllString(input, -1)

	for _, val := range codeList {
		_, exist := airportInfoMap[val]
		if exist {
			location := convertLocation(val, airportInfoMap)
			input = strings.ReplaceAll(input, val, location)
		}
	}

	return input
}

func convertLocation(input string, airportInfoMap map[string]AirportInfo) string {

	if airportInfoMap == nil {
		return input
	}

	airportData, ok := airportInfoMap[input]
	if !ok {
		return input
	}

	if strings.HasPrefix(input, "*") {
		return airportData.municipality
	}
	return airportData.name
}
