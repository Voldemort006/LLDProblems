package domain

type OrderLineItem struct {
	ID          string
	OrderID     string
	Description string
	TotalAmount int64
	Quantity    int
	Metadata    AuditMetadata
	OrderUnits  []*OrderUnit
}
