package utils

import "time"

const hourMs = int64(time.Hour / time.Millisecond)

func ConvertTimeToBucket(t time.Time) int64 {
	timeInMs := t.UnixMilli()

	// floor to hour
	bucket := (timeInMs / hourMs) * hourMs

	// if not exactly on the hour, move to next hour
	if timeInMs%hourMs != 0 {
		bucket += hourMs
	}

	return bucket
}

func BucketStartTime(bucket int64) time.Time {
	// bucket is the END time
	return time.UnixMilli(bucket - hourMs + 1).UTC()
}
