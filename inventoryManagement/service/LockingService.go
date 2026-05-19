package service

import (
	"fmt"
	"sync"
)

type LockingService struct {
	locks map[string]int
	mu    sync.Mutex
}

func NewLockingService() *LockingService {
	return &LockingService{
		locks: make(map[string]int),
	}
}

func (l *LockingService) AcquireLock(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	val, ok := l.locks[key]

	if !ok {
		l.locks[key] = 1
		return nil
	}

	if val == 1 {
		return fmt.Errorf("lock already acquired on key: %s", key)
	}

	l.locks[key] = 1

	return nil
}

func (l *LockingService) ReleaseLock(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	val, ok := l.locks[key]

	if !ok {
		return fmt.Errorf("key: %s doesn't exists", key)
	}

	if val != 1 {
		return fmt.Errorf("no lock found on key: %s", key)
	}

	l.locks[key] = 0

	return nil
}
