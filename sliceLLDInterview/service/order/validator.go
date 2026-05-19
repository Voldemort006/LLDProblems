package order

import "fmt"

const (
	maxLineItemsPerOrder   = 10
	maxQuantityPerLineItem = 10
)

// OrderValidator enforces placement-time invariants on an order request.
// ValidateOrderPlacement is the single entry point; all other methods are
// intentionally private so callers cannot bypass the facade and skip checks.
type OrderValidator struct{}

func NewOrderValidator() *OrderValidator {
	return &OrderValidator{}
}

// ValidateOrderPlacement runs every placement-time invariant in order and
// returns the first violation encountered.
func (orderValidator *OrderValidator) ValidateOrderPlacement(lineItems []LineItemWithUnitsInput) error {
	if err := orderValidator.assertLessThan10LineItems(lineItems); err != nil {
		return err
	}
	if err := orderValidator.assertEachLineItemQuantityWithinLimit(lineItems); err != nil {
		return err
	}
	return nil
}

func (orderValidator *OrderValidator) assertLessThan10LineItems(lineItems []LineItemWithUnitsInput) error {
	if len(lineItems) > maxLineItemsPerOrder {
		return fmt.Errorf("order cannot have more than %d line items, got %d", maxLineItemsPerOrder, len(lineItems))
	}
	return nil
}

func (orderValidator *OrderValidator) assertEachLineItemQuantityWithinLimit(lineItems []LineItemWithUnitsInput) error {
	for lineItemIndex, lineItem := range lineItems {
		if lineItem.Quantity > maxQuantityPerLineItem {
			return fmt.Errorf(
				"line item at position %d cannot have quantity more than %d, got %d",
				lineItemIndex, maxQuantityPerLineItem, lineItem.Quantity,
			)
		}
	}
	return nil
}
