package constants

type PaymentMode string

const (
	CARD PaymentMode = "CARD"
	UPG  PaymentMode = "UPG"
)

type TransactionStatus string

const (
	CREATED   TransactionStatus = "CREATED"
	INITIATED TransactionStatus = "INITIATED"
	SUCCESS   TransactionStatus = "SUCCESS"
	FAILED    TransactionStatus = "FAILED"
)

type MandateStatus string

const (
	ACTIVE    MandateStatus = "ACTIVE"
	INACTIVE  MandateStatus = "INACTIVE"
	PAUSED    MandateStatus = "PAUSED"
	CANCELLED MandateStatus = "CANCELLED"
)
