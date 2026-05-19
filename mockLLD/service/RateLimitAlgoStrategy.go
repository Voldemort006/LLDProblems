package service

import (
	"fmt"
	"mockLLD/domain"
	"sync"
)

type FixedWindowAlgorithm struct {
	UserRequests        map[string]map[int]int
	UserAllowedRequests map[string]int
	mu                  sync.RWMutex
}

func NewFixedWindowAlgo() *FixedWindowAlgorithm {
	return &FixedWindowAlgorithm{
		UserRequests:        make(map[string]map[int]int),
		UserAllowedRequests: make(map[string]int),
	}
}

func (fw *FixedWindowAlgorithm) AddRequest(userId string, secondBucket int) bool {
	// check if user is actually allowed to make this request
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.UserRequests[userId] == nil {
		fw.UserRequests[userId] = make(map[int]int)
		fw.UserRequests[userId][secondBucket] = 1
		return true
	}

	if fw.UserRequests[userId][secondBucket]+1 > fw.UserAllowedRequests[userId] {
		fmt.Printf("user %+v requests exceeded for time bucket: %+v\n", userId, secondBucket)
		return false
	}

	fw.UserRequests[userId][secondBucket]++

	return true
}

func (fw *FixedWindowAlgorithm) AddConfigForUser(userId string, config *domain.RateLimitConfig) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	fw.UserAllowedRequests[userId] = config.AllowedReqPerSec
}
