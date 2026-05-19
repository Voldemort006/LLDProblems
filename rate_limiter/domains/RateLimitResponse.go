package domains

import "time"

type RateLimitResponse struct {
	IsAllowed         bool
	RemainingRequests int64
	NextRetry         time.Time
	StatusCode        int
}
