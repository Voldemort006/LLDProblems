package service

import (
	"dezervLLD/constants"
	"dezervLLD/domain"
	"errors"
	"math/rand"
	"strconv"
	"sync"
	"time"
)

type MandateService struct {
	store map[string]*domain.Mandate
	mu    sync.RWMutex
}

func NewMandateService() *MandateService {
	return &MandateService{
		store: make(map[string]*domain.Mandate),
	}
}

func (ms *MandateService) CreateMandate(mode constants.PaymentMode, pgMandateId string, nextExecutionAt time.Time, userId string, amount int64) *domain.Mandate {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	id := "mandate-" + strconv.Itoa(rand.Int())

	ms.store[id] = &domain.Mandate{
		Id:              id,
		Mode:            mode,
		PgMandateId:     pgMandateId,
		NextExecutionAt: nextExecutionAt,
		LastExecutedAt:  time.Unix(0, 0),
		UserId:          userId,
		Amount:          amount,
	}

	return ms.store[id]
}

func (ms *MandateService) SetLastExecutedAt(id string, t time.Time) (*domain.Mandate, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if _, ok := ms.store[id]; !ok {
		return nil, errors.New("mandate not found")
	}

	ms.store[id].LastExecutedAt = t

	return ms.store[id], nil
}

func (ms *MandateService) SetNextExecutionTime(id string, t time.Time) (*domain.Mandate, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if _, ok := ms.store[id]; !ok {
		return nil, errors.New("mandate not found")
	}

	ms.store[id].NextExecutionAt = t

	return ms.store[id], nil
}
