package handler

import (
	"fmt"
	"strings"
	"time"
)

// Displays progress bar in the terminal window.
func ProgressDisplay(startJob, endJob int, errFlag bool) {
	if startJob > endJob {
		startJob, endJob = endJob, startJob
	}
	totalJobs := 100
	for i := startJob; i < endJob; i++ {
		time.Sleep(100 * time.Millisecond)
		progressBar(i+1, endJob, totalJobs, "Progress", "Complete", errFlag)
	}
}

func progressBar(iteration, endJob, total int, prefix, suffix string, errFlag bool) {
	loadingText := map[int]string{
		1: " | Checking input arguments...",
		2: " | Reading input...           ",
		3: " | Loading airport info...    ",
		4: " | Checking data...           ",
		5: " | Printing output...         ",
		6: " | Displaying data...         ",
	}
	length := 50
	fill := "━"
	percent := float64(iteration) / float64(total) * 100
	filledLength := int(length * iteration / total)
	end := "🛩️"

	if iteration == endJob {
		if errFlag {
			end = "💥"
		} else {
			end = "🛩️"

		}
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
	case percent >= float64(dataPart/len(loadingText)*4) && percent < float64(dataPart/len(loadingText)*5):
		suffix = suffix + loadingText[5]
	case percent >= float64(dataPart/len(loadingText)*5):
		suffix = suffix + loadingText[6]
	}

	bar := "\033[31m" + strings.Repeat(fill, filledLength) + "\033[0m" + end + strings.Repeat("·", (length-filledLength))
	fmt.Printf("\r%s [%s ] %.3g%% %s", prefix, bar, percent, suffix)
	if iteration == total || iteration == endJob && errFlag {
		fmt.Println()
	}
}
