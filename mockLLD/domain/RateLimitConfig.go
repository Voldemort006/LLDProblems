package domain

type RateLimitConfig struct {
	Name             string
	AllowedReqPerSec int
	// add more config for sliding window
	// add more config for leaky bucket algorithm
}
