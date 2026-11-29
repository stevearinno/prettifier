package handler

import "os"

func Help(helpNo int) {
	helpString := "itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv\n"

	switch helpNo {
	case 1: // displays help information, no error
		os.Stdout.WriteString(helpString)
	case 2: // displays help information, error
		os.Stderr.WriteString(helpString)
	}
}

func Error(argNo int) {

	error1 := "Input not found.\n"
	error2 := "Airport lookup not found.\n"
	error3 := "Airport lookup malformed.\n"
	error4 := "Airport file not found.\n"
	error5 := "Output file error.\n"
	error6 := "Error in writing to output file.\n"
	error7 := "Error in reading to csv file.\n"
	error8 := "Error in reading input file.\n"

	var errMessage string

	switch argNo {
	case 1:
		errMessage = error1
	case 2:
		errMessage = error2
	case 3:
		errMessage = error3
	case 4:
		errMessage = error4
	case 5:
		errMessage = error5
	case 6:
		errMessage = error6
	case 7:
		errMessage = error7
	case 8:
		errMessage = error8
	}

	os.Stderr.WriteString(errMessage)
}
