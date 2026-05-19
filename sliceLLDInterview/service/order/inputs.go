package order

type UnitInput struct {
	VariantID string
	Amount    int64
	Tax       int64
}

type LineItemInput struct {
	Description string
	TotalAmount int64
	Quantity    int
}

type LineItemWithUnitsInput struct {
	LineItemInput
	Units []UnitInput
}
