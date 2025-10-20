package utils

import (
	"sort"
	"time"
)

// GetTs: to obtain a timestamp in standard format
func GetTs() string {
	// Formato standard YYYY-MM-DD HH:MM:SS
	return time.Now().Format("2006-01-02 15:04:05")
}

func GetDurationAvg(durations []time.Duration) time.Duration {
	var total time.Duration
	for _, d := range durations {
		total += d
	}
	if len(durations) == 0 {
		return 0
	}
	return total / time.Duration(len(durations))
}

func GetDurationPercentile(durations []time.Duration, percentile float64) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	sortedDurations := make([]time.Duration, len(durations))
	copy(sortedDurations, durations)
	sort.Slice(sortedDurations, func(i, j int) bool {
		return sortedDurations[i] < sortedDurations[j]
	})
	index := int((percentile / 100) * float64(len(sortedDurations)-1))

	return sortedDurations[index]
}
