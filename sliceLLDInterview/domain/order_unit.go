package domain

type OrderUnit struct {
	ID              string
	OrderLineItemID string
	VariantID       string
	Amount          int64
	Tax             int64
	Metadata        AuditMetadata
}
