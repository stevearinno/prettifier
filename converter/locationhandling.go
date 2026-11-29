package converter

import (
	"regexp"
	"strings"
)

var aiportInFmt = regexp.MustCompile(`\*?#[A-Za-z0-9]{3}\b|\*?##[A-Za-z0-9]{4}\b`)

func Location(text string, airportInfoMap map[string]AirportInfo) string {
	codeList := aiportInFmt.FindAllString(text, -1)

	for _, val := range codeList {
		_, exist := airportInfoMap[val]
		if exist {
			location := locationFormatter(val, airportInfoMap)
			text = strings.ReplaceAll(text, val, location)
		}
	}

	return text
}

func locationFormatter(s string, airportInfoMap map[string]AirportInfo) string {

	if airportInfoMap == nil {
		return s
	}

	airportData, ok := airportInfoMap[s]
	if !ok {
		return s
	}

	if strings.HasPrefix(s, "*") {
		return airportData.municipality
	}
	return airportData.name
}
