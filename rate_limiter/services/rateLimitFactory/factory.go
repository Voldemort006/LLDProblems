package rateLimitFactory

type RateLimitFactory struct {
	RateLimitAlgo IRateLimit
}

func NewRateLimitFactory(val int64) *RateLimitFactory {
	if val == 1 {
		return &RateLimitFactory{
			RateLimitAlgo: NewTokenBucketRateLimiting(),
		}
	}

	return nil
}
