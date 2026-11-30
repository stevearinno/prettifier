package handler

import (
	"strings"
	"fmt"
	"time"
)

// Displays progress bar in the terminal window.
func ProgressDisplay() {
	 totalJobs := 10
	for i := 0; i < totalJobs; i++{
		time.Sleep(500 * time.Millisecond)
		progressBar(i+1, totalJobs, "Progress", "Complete")
	}
}

func progressBar(iteration, total int, prefix, suffix string) {
	loadingText := map[int]string{
		1 : " | Reading input...        ",
		2 : " | Loading airport info... ",
		3 : " | Checking data...        ",
		4 : " | Printing output...      ",
		5 : " | Displaying data...      ",
	}
	length := 50
	fill := "━"
	percent := float64(iteration) / float64(total) *100
	filledLength := int(length * iteration/total)
	end := "🛩️"

	if iteration == total {
		end = "🛩️"
	}

	dataPart := 100
	switch {
	case percent < float64(dataPart/len(loadingText)):
		suffix = suffix + loadingText[1]
	case percent >= float64(dataPart/len(loadingText)) && percent < float64(dataPart/len(loadingText)*2):
		suffix = suffix + loadingText[2]
	case percent >= float64(dataPart/len(loadingText)*2) && percent < float64(dataPart/len(loadingText)*3):
		suffix = suffix + loadingText[3]
	case percent >= float64(dataPart/len(loadingText)*3) && percent < float64(dataPart/len(loadingText)*4):
		suffix = suffix + loadingText[4]
	case percent <= float64(dataPart/len(loadingText)*5):
		suffix = suffix + loadingText[5]
	}

	bar := "\033[31m" + strings.Repeat(fill, filledLength) + "\033[0m" + end + strings.Repeat("·", (length-filledLength))
	fmt.Printf("\r%s [%s ] %.3g%% %s", prefix, bar, percent, suffix)
	if iteration == total {
		fmt.Println()
	}
}