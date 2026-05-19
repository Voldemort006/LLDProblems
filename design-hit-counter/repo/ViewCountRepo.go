package repo

import (
	"sync"
)

type ViewCountRepo struct {
	ViewCounts map[string]int64
	mu         sync.RWMutex
}

func NewViewCountRepo() *ViewCountRepo {
	return &ViewCountRepo{
		ViewCounts: make(map[string]int64),
	}
}

func (vc *ViewCountRepo) ReadAll() map[string]int64 {
	vc.mu.RLock()
	defer vc.mu.RUnlock()

	return vc.ViewCounts
}

func (vc *ViewCountRepo) IncrementCounter(endpoint string) int64 {
	vc.mu.Lock()
	defer vc.mu.Unlock()

	if _, ok := vc.ViewCounts[endpoint]; !ok {
		vc.ViewCounts[endpoint] = 0
	}

	vc.ViewCounts[endpoint]++

	return vc.ViewCounts[endpoint]
}
