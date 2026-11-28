package main

import (
	"strings"
)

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
