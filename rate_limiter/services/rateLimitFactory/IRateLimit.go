package rateLimitFactory

import "rate_limiter/domains"

type IRateLimit interface {
	IsAllowed(req *domains.Request) *domains.RateLimitResponse
}
