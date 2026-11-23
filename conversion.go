package main

import (
	"encoding/csv"
	"os"
)

type AirportData struct {
	name string
	country  string
	municipality string
	icao string
	iata string
	coordinates string
}

// there might be invalid data for name and municipality

// converts .csv data to array of structs
func createairportlist (data [][]string) []AirportData, int {
	var airportList []AirportData
	rowCount := 0

	for i, line := range data{
		if i>0 { // omit header line
			var rec AirportData
			for j, field := range line {
				switch j {
				case 0:
					rec.name = field
				case 1:
					rec.country = field
				case 2:
					rec.municipality = field
				case 3:
					rec.icao = field
				case 4:
					rec.iata = field
				case 5:
					rec.coordinates = field
				}
			}
		}
		airportList = append(airportList, rec)
		rowCount++
	}

	return airportList, rowCount
}

// converts array of structs to map

func createairportmap(data []AirportData, rowCount int) map[string]string {
	m := make(map[string]string, rowCount)
}

func convertCode (line, airportFile) (string, error) {
	airFile, err := os.Open(airportFile)
	if err != nil {
		return "", err
	}
	defer airFile.Close()

	csvReader := csv.NewReader(airFile)

}