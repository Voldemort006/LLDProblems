package domain

type RefundUnit struct {
	ID           string
	RefundID     string
	VariantID    string
	RefundAmount int64
	RefundTax    int64
	Metadata     AuditMetadata
}
