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

type TransactionService struct {
	store map[string]*domain.Transaction
	mu    sync.RWMutex
}

func NewTransactionService() *TransactionService {
	return &TransactionService{
		store: make(map[string]*domain.Transaction),
	}
}

type Transaction struct {
	Id        string
	Status    constants.PaymentMode
	MandateId string
	Retries   int
	Amount    int64
	RunAt     time.Time
}

func (service *TransactionService) AddTransaction(mandateId string, status constants.TransactionStatus, amount int64, runAt time.Time) *domain.Transaction {
	service.mu.Lock()
	defer service.mu.Unlock()

	id := "txn-" + strconv.Itoa(rand.Int())

	service.store[id] = &domain.Transaction{
		Id:        id,
		MandateId: mandateId,
		Status:    status,
		Retries:   0,
		Amount:    amount,
		RunAt:     runAt,
	}

	return service.store[id]
}

func (service *TransactionService) UpdateStatus(id string, status constants.TransactionStatus) (*domain.Transaction, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	if _, ok := service.store[id]; !ok {
		return nil, errors.New("transaction not found")
	}

	service.store[id].Status = status

	return service.store[id], nil
}

func (service *TransactionService) GetDueTransactions(t time.Time) []*domain.Transaction {
	service.mu.RLock()
	defer service.mu.RUnlock()

	transactions := make([]*domain.Transaction, 0)

	for _, transaction := range service.store {
		if transaction.RunAt.Before(t) && transaction.Status == constants.CREATED {
			transactions = append(transactions, transaction)
		}
	}

	return transactions
}
