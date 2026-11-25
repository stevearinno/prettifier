package main

import (
	"regex"
	"strings"
	"io"
	"errors"
)

type AirportInfo struct {
	name string
	municipality string
	coordinates string
}

func createAirportMap (airportFile string) (map[]AirportInfo, error) {

	AirportList := make(map[]AirportInfo)

	// opens airport info csv file
	airFile, csvFileError := os.Open(airportFile)
	if csvFileError != nil {
		return AirportList, csvFileError
	}
	defer airFile.Close()

	csvReader := csv.NewReader(airFile)

	for {
		row, csvRowErr := csvReader.Read()
		if csvRowErr == io.EOF {
			break
		}
		if csvRowErr != nil {
			return AirportList, csvRowErr
		}

		fields := strings.Split(fields, ",")
		if len(fields) != 6 {
			return AirportList, errors.New("malformed list")
		}

		// choose to which fields correlate with structure value

	}

}