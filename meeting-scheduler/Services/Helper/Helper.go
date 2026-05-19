package Helper

import (
	"strconv"
)

func GetInterval(StartTime string, Duration int64) []int64 {
	start := ConvertStartTimeToMinutes(StartTime)

	return []int64{
		start,
		start + Duration,
	}
}

func CheckIntersection(first, second []int64) bool {
	if second[0] <= first[0] {
		third := second
		second = first
		first = third
	}

	return first[1] > second[0]
}

func ConvertStartTimeToMinutes(startTime string) int64 {
	hours, _ := strconv.Atoi(startTime[0:2])
	minutes, _ := strconv.Atoi(startTime[2:4])

	return int64(hours*60 + minutes)
}
