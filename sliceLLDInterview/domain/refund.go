package domain

type Refund struct {
	ID          string
	UserID      string
	OrderID     string
	Metadata    AuditMetadata
	RefundUnits []*RefundUnit
}
