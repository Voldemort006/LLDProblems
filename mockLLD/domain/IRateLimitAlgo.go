package domain

type IRateLimitAlgo interface {
	AddConfigForUser(userId string, config *RateLimitConfig)
	AddRequest(userId string, secondBucket int) bool
}
