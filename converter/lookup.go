package converter

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strings"
)

// AirportInfo is a struct containing the airport name, municipality, and the coordinates.
type AirportInfo struct {
	Name         string
	Municipality string
	Coordinates  string
}

// Converts csv file of airport info into map data structure.
func AirportMap(airportFile string) (map[string]AirportInfo, error) {

	AirportList := make(map[string]AirportInfo)

	// opens airport info csv file
	airFile, csvFileError := os.Open("./" + airportFile)
	if csvFileError != nil {
		return AirportList, csvFileError
	}
	defer airFile.Close()

	csvReader := csv.NewReader(airFile)

	nameIdx, isoIdx, munIdx, coordIdx, icaoIdx, iataIdx := -1, -1, -1, -1, -1, -1
	var fName, fIso, fMuni, fICAO, fIATA, fCoord string
	rowNo := 0

	for {
		row, csvRowErr := csvReader.Read()

		if csvRowErr == io.EOF && rowNo != 0 {
			break
		}
		if csvRowErr != nil {
			return AirportList, csvRowErr
		}

		// splits the row into fields
		if len(row) != 6 {
			return AirportList, errors.New("malformed list")
		}

		// choose to which fields correlate with structure value
		if rowNo == 0 {

			for i, val := range row {
				switch val {
				case "name":
					if nameIdx != -1 {
						return AirportList, errors.New("malformed list")
					}
					nameIdx = i
				case "municipality":
					if munIdx != -1 {
						return AirportList, errors.New("malformed list")
					}
					munIdx = i
				case "coordinates":
					if coordIdx != -1 {
						return AirportList, errors.New("malformed list")
					}
					coordIdx = i
				case "icao_code":
					if icaoIdx != -1 {
						return AirportList, errors.New("malformed list")
					}
					icaoIdx = i
				case "iata_code":
					if iataIdx != -1 {
						return AirportList, errors.New("malformed list")
					}
					iataIdx = i
				case "iso_country":
					if isoIdx != -1 {
						return AirportList, errors.New("malformed list")
					}
					isoIdx = i
				default:
					return AirportList, errors.New("malformed list")
				}
			}
			rowNo++
			continue
		}

		fName = row[nameIdx]
		fIso = row[isoIdx]
		fMuni = row[munIdx]
		fICAO = row[icaoIdx]
		fIATA = row[iataIdx]
		fCoord = row[coordIdx]

		// checks if some fields are empty
		if strings.TrimSpace(fName) == "" || strings.TrimSpace(fMuni) == "" || strings.TrimSpace(fICAO) == "" || strings.TrimSpace(fIATA) == "" || strings.TrimSpace(fCoord) == "" || strings.TrimSpace(fIso) == "" {
			return AirportList, errors.New("malformed list")
		}

		// assigns the corresponding fields to AirportInfo data
		AirportList["#"+fIATA] = AirportInfo{fName, fMuni, fCoord}
		AirportList["##"+fICAO] = AirportInfo{fName, fMuni, fCoord}
		AirportList["*#"+fIATA] = AirportInfo{fName, fMuni, fCoord}
		AirportList["*##"+fICAO] = AirportInfo{fName, fMuni, fCoord}

		rowNo++

	}

	return AirportList, nil

}
