package internal

import (
	"fmt"
	"rate_limiter/domains"
	"sync"
	"time"
)

type LockingService struct {
	mutex sync.Mutex
	locks map[string]bool
}

func NewLockingService() *LockingService {
	return &LockingService{
		mutex: sync.Mutex{},
		locks: make(map[string]bool),
	}
}

func (l *LockingService) lock(key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if _, exists := l.locks[key]; exists {
		return false
	}

	l.locks[key] = true
	return true
}

func (l *LockingService) AcquireLockWithRetries(key string, r *domains.RetryConfig) bool {
	for retry := 1; retry <= r.MaxRetries; retry++ {
		if l.lock(key) {
			return true
		}

		time.Sleep(time.Duration(retry) * time.Second)
	}

	return false
}

func (l *LockingService) Unlock(key string) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if _, ok := l.locks[key]; !ok {
		return fmt.Errorf("trying to unlock %s and not found", key)
	}

	delete(l.locks, key)

	return nil
}
