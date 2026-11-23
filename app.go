package main

import (
	// "errors"
	"strings"
	"os"
)

func Run(args []string) int{

	if len(args) == 1 && strings.TrimSpace(args[0]) == "-h" {
		PrintHelp()
		return  0
	}
	if len(args) != 3 {
		PrintHelp()
		return 1
	}

	return 0
}

func PrintHelp() {
	os.Stdout.WriteString("itinerary usage:\n")
	os.Stdout.WriteString("go run . ./input.txt ./output.txt ./airport-lookup.csv\n")
}