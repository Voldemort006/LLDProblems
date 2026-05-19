package repository

import (
	"fmt"
	"sync"
	"testing"
)

func TestTokenBucketRateLimitsTable_ConcurrentAccess(t *testing.T) {
	table := NewTokenBucketRateLimitsTable(100, 10)
	var wg sync.WaitGroup
	numGoroutines := 100
	numIterations := 100

	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			clientId := fmt.Sprintf("client-%d", id%10) // Mix of same and different clients
			for j := 0; j < numIterations; j++ {
				table.GetTokenBucketLastFillTime(clientId)
				table.IncrementTokens(clientId, 1)
				table.GetTokens(clientId)
			}
		}(i)
	}
	wg.Wait()
}

func TestFixedWindowRateLimitTable_ConcurrentAccess(t *testing.T) {
	table := NewRateLimitTable()
	var wg sync.WaitGroup
	numGoroutines := 100
	numIterations := 100

	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			clientId := fmt.Sprintf("client-%d", id%10)
			timeBucket := int64(123456789)
			for j := 0; j < numIterations; j++ {
				table.AddReqInTimeBucket(clientId, timeBucket)
				table.GetReqInTimeBucket(clientId, timeBucket)
			}
		}(i)
	}
	wg.Wait()
}
