package converter

import (
	"regexp"
	"strings"
)

// airportInFmt is the airport input format.
// There can be 4 of input format:
// 1. IATA code (3 letters) with prefix # for airport name
// 2. IATA code (3 letters) with prefix *# for municipality
// 3. ICAO code (4 letters) with prefix ## for airport name
// 4. ICAO code (4 letters) with prefix *## for municipality
var aiportInFmt = regexp.MustCompile(`\*?#[A-Za-z0-9]{3}\b|\*?##[A-Za-z0-9]{4}\b`)

// Converts the airport codes to the corresponding location or municipality.
// It supports both IATA and ICAO codes based on the prefix # or ##.
// Additional prefix * indicates municipality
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
		return colorInvalid + s + colorReset
	}

	airportData, ok := airportInfoMap[s]
	if !ok {
		return colorInvalid + s + colorReset
	}

	if strings.HasPrefix(s, "*") {
		return colorCity + airportData.Municipality + colorReset
	}
	return colorAirport + airportData.Name + colorReset
}
