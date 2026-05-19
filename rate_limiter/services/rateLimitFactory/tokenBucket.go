package rateLimitFactory

import (
	"fmt"
	"rate_limiter/domains"
	"rate_limiter/repository"
	"rate_limiter/services/internal"
	"time"
)

const BucketCapacity = 5
const RefillRatePerSecond = 1

type TokenBucketRateLimiting struct {
	TokenBucketTable *repository.TokenBucketRateLimitsTable
	LockingService   *internal.LockingService
	RetryConfig      *domains.RetryConfig
}

func NewTokenBucketRateLimiting() *TokenBucketRateLimiting {
	return &TokenBucketRateLimiting{
		LockingService:   internal.NewLockingService(),
		TokenBucketTable: repository.NewTokenBucketRateLimitsTable(BucketCapacity, RefillRatePerSecond),
		RetryConfig: &domains.RetryConfig{
			MaxRetries: 3,
			Backoff:    time.Millisecond * 10,
		},
	}
}

func (t *TokenBucketRateLimiting) IsAllowed(req *domains.Request) *domains.RateLimitResponse {
	if !t.LockingService.AcquireLockWithRetries(req.ClientId, t.RetryConfig) {
		fmt.Printf("returning without acquiring lock %s\n", req.ClientId)
		return &domains.RateLimitResponse{
			IsAllowed:         false,
			RemainingRequests: 0,
			NextRetry:         time.UnixMilli(req.Timestamp + 1),
			StatusCode:        503,
		}
	}

	defer func(LockingService *internal.LockingService, clientId string) {
		err := t.LockingService.Unlock(clientId)
		if err != nil {
			fmt.Println("Error unlocking token bucket locking: ", err)
		}
	}(t.LockingService, req.ClientId)

	totalTokensToRefill := (req.Timestamp - t.TokenBucketTable.GetTokenBucketLastFillTime(req.ClientId)) * RefillRatePerSecond

	totalTokens := min(totalTokensToRefill+t.TokenBucketTable.GetTokens(req.ClientId), t.TokenBucketTable.Capacity)

	if totalTokens <= 0 {
		return &domains.RateLimitResponse{
			IsAllowed:         false,
			RemainingRequests: 0,
			NextRetry:         time.UnixMilli(req.Timestamp + 1),
			StatusCode:        429,
		}
	}

	totalTokens--

	t.TokenBucketTable.SetTokens(req.ClientId, totalTokens)

	t.TokenBucketTable.SetTokenBucketLastFillTime(req.ClientId, req.Timestamp)

	return &domains.RateLimitResponse{
		IsAllowed:         true,
		RemainingRequests: totalTokens,
		NextRetry:         time.UnixMilli(req.Timestamp),
		StatusCode:        200,
	}
}
