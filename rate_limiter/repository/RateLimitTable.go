package repository

import "sync"

type FixedWindowRateLimitTable struct {
	FixedWindowRateLimits map[string]map[int64]int64
	mu                    sync.RWMutex
}

func NewRateLimitTable() *FixedWindowRateLimitTable {
	return &FixedWindowRateLimitTable{
		FixedWindowRateLimits: make(map[string]map[int64]int64),
	}
}

func (r *FixedWindowRateLimitTable) AddReqInTimeBucket(clientId string, timeBucket int64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.FixedWindowRateLimits[clientId]; !ok {
		r.FixedWindowRateLimits[clientId] = make(map[int64]int64)
	}

	r.FixedWindowRateLimits[clientId][timeBucket]++
}

func (r *FixedWindowRateLimitTable) GetReqInTimeBucket(clientId string, timeBucket int64) int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.FixedWindowRateLimits[clientId][timeBucket]
}
