package domain

import (
	"dezervLLD/constants"
	"time"
)

type Mandate struct {
	Id              string
	Mode            constants.PaymentMode
	UserId          string
	PgMandateId     string
	Status          constants.MandateStatus
	NextExecutionAt time.Time
	Amount          int64
	LastExecutedAt  time.Time
}
