package service

import (
	"mockLLD/domain"
	"sync"
	"time"
)

type RateLimitService struct {
	UserIdToAlgoMap map[string]domain.IRateLimitAlgo
	mu              sync.Mutex
}

// check if this can be improved
var once sync.Once

var FixedWindowAlgo domain.IRateLimitAlgo

func NewRateLimitService() *RateLimitService {
	FixedWindowAlgo = NewFixedWindowAlgo()

	return &RateLimitService{
		UserIdToAlgoMap: make(map[string]domain.IRateLimitAlgo),
	}
}

func (rs *RateLimitService) AddRateLimitConfig(userId string, config *domain.RateLimitConfig) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.UserIdToAlgoMap[userId] = GetRateLimitFactory(config.Name)

	rs.UserIdToAlgoMap[userId].AddConfigForUser(userId, config)
}

func (rs *RateLimitService) IsAllowed(userId string) bool {
	rateLimitAlgo, ok := rs.UserIdToAlgoMap[userId]

	if !ok {
		return false // fail close, no config found for the given user
	}

	return rateLimitAlgo.AddRequest(userId, time.Now().Second())
}

// implement singleton pattern
func GetRateLimitFactory(name string) domain.IRateLimitAlgo {
	switch name {
	case "FixedWindow":
		return FixedWindowAlgo
	default:
		panic("Invalid config provided")
	}
}
