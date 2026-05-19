package service

import (
	"dezervLLD/constants"
	"dezervLLD/domain"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

type PaymentService struct {
	MandateService     *MandateService
	TransactionService *TransactionService
}

func NewPaymentService(mandateService *MandateService, transactionService *TransactionService) *PaymentService {
	return &PaymentService{
		MandateService:     mandateService,
		TransactionService: transactionService,
	}
}

func (service *PaymentService) CreateMandate(mode constants.PaymentMode, pgMandateId string, nextExecutionAt time.Time, userId string, amount int64) (*domain.Mandate, error) {
	mandate := service.MandateService.CreateMandate(mode, pgMandateId, nextExecutionAt, userId, amount)

	if mandate == nil {
		return nil, errors.New("CreateMandate failed")
	}

	service.TransactionService.AddTransaction(mandate.Id, constants.CREATED, amount, nextExecutionAt)

	return mandate, nil
}

func (service *PaymentService) executeTransaction(txn *domain.Transaction) error {
	t := time.Now()

	txn, err := service.TransactionService.UpdateStatus(txn.Id, constants.INITIATED)

	if err != nil {
		return err
	}

	isSuccess := service.CallPaymentProvider(txn.Amount)

	fmt.Printf("txn %+v is %v\n", txn.Id, isSuccess)

	if isSuccess {
		txn, err = service.TransactionService.UpdateStatus(txn.Id, constants.SUCCESS)

		if err != nil {
			return err
		}

		service.MandateService.SetLastExecutedAt(txn.MandateId, t)
		m, _ := service.MandateService.SetNextExecutionTime(txn.MandateId, t.Add(10*time.Second))

		service.TransactionService.AddTransaction(txn.MandateId, constants.CREATED, m.Amount, t.Add(10*time.Second))
	} else {
		txn, err = service.TransactionService.UpdateStatus(txn.Id, constants.FAILED)

		if err != nil {
			return err
		}

		txn.Retries = txn.Retries + 1
		txn.RunAt = t.Add(3 * time.Second)
		txn.Status = constants.CREATED
	}

	return nil
}

func (service *PaymentService) CallPaymentProvider(amount int64) bool {
	return rand.Int()%5 < 3
}
