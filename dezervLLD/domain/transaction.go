package domain

import (
	"dezervLLD/constants"
	"time"
)

type Transaction struct {
	Id        string
	Status    constants.TransactionStatus
	MandateId string
	Retries   int
	Amount    int64
	RunAt     time.Time
}
