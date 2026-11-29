package converter

import (
	"regexp"
	"strings"
)

var aiportInFmt = regexp.MustCompile(`\*?#[A-Za-z0-9]{3}\b|\*?##[A-Za-z0-9]{4}\b`)

func Location(input string, airportInfoMap map[string]AirportInfo) string {
	codeList := aiportInFmt.FindAllString(input, -1)

	for _, val := range codeList {
		_, exist := airportInfoMap[val]
		if exist {
			location := locationFormatter(val, airportInfoMap)
			input = strings.ReplaceAll(input, val, location)
		}
	}

	return input
}

func locationFormatter(input string, airportInfoMap map[string]AirportInfo) string {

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
