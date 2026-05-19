package service

import "time"

type TransactionExecutionJob struct {
	TransactionService *TransactionService
	PaymentService     *PaymentService
}

func NewTransactionExecutionJob(txnService *TransactionService, paymentService *PaymentService) *TransactionExecutionJob {
	return &TransactionExecutionJob{
		TransactionService: txnService,
		PaymentService:     paymentService,
	}
}

func (job *TransactionExecutionJob) Execute() {
	for {
		transactions := job.TransactionService.GetDueTransactions(time.Now())

		for _, transaction := range transactions {
			go job.PaymentService.executeTransaction(transaction)
		}

		time.Sleep(1 * time.Second)
	}
}
