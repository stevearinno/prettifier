package main

func convertLocation(input string, aiportInfoMap map[string]AirportInfo) string {
	return aiportInfoMap[input].name
}
