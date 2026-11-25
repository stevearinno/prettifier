package main

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strings"
)

type AirportInfo struct {
	name         string
	municipality string
	coordinates  string
}

func createAirportMap(airportFile string) (map[string]AirportInfo, error) {

	AirportList := make(map[string]AirportInfo)

	// opens airport info csv file
	airFile, csvFileError := os.Open(airportFile)
	if csvFileError != nil {
		return AirportList, csvFileError
	}
	defer airFile.Close()

	csvReader := csv.NewReader(airFile)

	nameIdx, munIdx, coordIdx, icaoIdx, iataIdx := -1, -1, -1, -1, -1
	var fName, fMuni, fICAO, fIATA, fCoord string

	for {
		row, csvRowErr := csvReader.Read()
		if csvRowErr == io.EOF {
			break
		}
		if csvRowErr != nil {
			return AirportList, csvRowErr
		}

		// splits the row into fields
		fields := strings.Split(fields, ",")
		if len(fields) != 6 {
			return AirportList, errors.New("malformed list")
		}

		// choose to which fields correlate with structure value
		if row == 0 {

			for i, val := range fields {
				switch val {
				case "name":
					nameIdx = i
				case "municipality":
					munIdx = i
				case "coordinates":
					coordIdx = i
				case "icao_code":
					icaoIdx = i
				case "iata_code":
					iataIdx = i
				}
			}
		}

		fName = fields[nameIdx]
		fMuni = fields[munIdx]
		fICAO = fields[icaoIdx]
		fIATA = fields[iataIdx]
		fCoord = fields[coordIdx]

		// assigns the corresponding fields to AirportInfo data
		AirportList["#"+fIATA] = AirportInfo{fName, fMuni, fCoord}
		AirportList["##"+fICAO] = AirportInfo{fName, fMuni, fCoord}
		AirportList["*#"+fIATA] = AirportInfo{fName, fMuni, fCoord}
		AirportList["*#"+fICAO] = AirportInfo{fName, fMuni, fCoord}

	}

	return AirportList, nil

}
