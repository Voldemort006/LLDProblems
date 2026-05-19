package domains

import "time"

type RetryConfig struct {
	MaxRetries int
	Backoff    time.Duration
}
