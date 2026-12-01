package handler

import "os"

// Prints the help text using either Stdout or Stderr depending on the case.
func Help(helpNo int) {
	helpString := "itinerary usage:\ngo run . ./input.txt ./output.txt ./airport-lookup.csv\n"

	switch helpNo {
	case 1: // displays help information, no error
		os.Stdout.WriteString(helpString)
	case 2: // displays help information, error
		os.Stderr.WriteString(helpString)
	}
}

// Prints error messages.
func Error(argNo int) {

	error1 := "Input not found.\n"
	error2 := "Airport lookup malformed.\n"
	error3 := "Airport file not found.\n"
	error4 := "Error in writing to output file.\n"
	error5 := "Error in reading input file.\n"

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
	default:
		errMessage = "error code not available\n"
	}

	os.Stderr.WriteString(errMessage)
}
