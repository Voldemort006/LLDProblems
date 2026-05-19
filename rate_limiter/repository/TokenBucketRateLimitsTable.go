package repository

import (
	"sync"
)

type TokenBucketRateLimitsTable struct {
	Capacity            int64
	refillRatePerSecond int64
	Bucket              sync.Map
}

type Bucket struct {
	Tokens         int64
	LastRefillTime int64
	mu             sync.RWMutex
}

func NewTokenBucketRateLimitsTable(capacity int64, refillRatePerSecond int64) *TokenBucketRateLimitsTable {
	return &TokenBucketRateLimitsTable{
		Capacity:            capacity,
		refillRatePerSecond: refillRatePerSecond,
	}
}

func NewBucket() *Bucket {
	return &Bucket{
		Tokens:         0,
		LastRefillTime: 1769249397,
	}
}

func (t *TokenBucketRateLimitsTable) GetOrCreateBucket(clientId string) *Bucket {
	actual, _ := t.Bucket.LoadOrStore(clientId, NewBucket())

	return actual.(*Bucket)
}

func (t *TokenBucketRateLimitsTable) GetTokenBucketLastFillTime(clientId string) int64 {
	bucket := t.GetOrCreateBucket(clientId)

	//bucket.mu.Lock()
	//defer bucket.mu.Unlock()

	return bucket.LastRefillTime
}

func (t *TokenBucketRateLimitsTable) SetTokens(clientId string, tokens int64) {
	bucket := t.GetOrCreateBucket(clientId)

	//bucket.mu.Lock()
	//defer bucket.mu.Unlock()

	bucket.Tokens = tokens
}

func (t *TokenBucketRateLimitsTable) SetTokenBucketLastFillTime(clientId string, lastFillTime int64) {
	bucket := t.GetOrCreateBucket(clientId)

	//bucket.mu.Lock()
	//defer bucket.mu.Unlock()

	bucket.LastRefillTime = lastFillTime
}

func (t *TokenBucketRateLimitsTable) GetTokens(clientId string) int64 {
	bucket := t.GetOrCreateBucket(clientId)

	//bucket.mu.Lock()
	//defer bucket.mu.Unlock()

	return bucket.Tokens
}
