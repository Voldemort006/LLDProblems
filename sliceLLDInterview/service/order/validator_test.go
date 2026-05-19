package order

import (
	"strings"
	"testing"
)

func TestValidateOrderPlacement_FailsWhenMoreThan10LineItems(t *testing.T) {
	orderValidator := NewOrderValidator()
	lineItems := buildLineItemsWithQuantityOne(maxLineItemsPerOrder + 1)

	err := orderValidator.ValidateOrderPlacement(lineItems)

	if err == nil {
		t.Fatalf("expected validation error for %d line items, got nil", len(lineItems))
	}
	if !strings.Contains(err.Error(), "more than 10 line items") {
		t.Errorf("expected error to mention line item limit, got: %v", err)
	}
}

func TestValidateOrderPlacement_FailsWhenLineItemQuantityExceedsLimit(t *testing.T) {
	orderValidator := NewOrderValidator()
	lineItems := []LineItemWithUnitsInput{
		{
			LineItemInput: LineItemInput{
				Description: "Wireless Headphones",
				TotalAmount: 4999,
				Quantity:    maxQuantityPerLineItem + 1,
			},
		},
	}

	err := orderValidator.ValidateOrderPlacement(lineItems)

	if err == nil {
		t.Fatalf("expected validation error for line item quantity %d, got nil",
			lineItems[0].Quantity)
	}
	if !strings.Contains(err.Error(), "quantity more than 10") {
		t.Errorf("expected error to mention quantity limit, got: %v", err)
	}
}

func TestValidateOrderPlacement_PassesAtBoundaries(t *testing.T) {
	orderValidator := NewOrderValidator()
	lineItems := buildLineItemsWithQuantity(maxLineItemsPerOrder, maxQuantityPerLineItem)

	if err := orderValidator.ValidateOrderPlacement(lineItems); err != nil {
		t.Fatalf("expected no error at boundary (10 line items, quantity 10 each), got: %v", err)
	}
}

func buildLineItemsWithQuantityOne(count int) []LineItemWithUnitsInput {
	return buildLineItemsWithQuantity(count, 1)
}

func buildLineItemsWithQuantity(count, quantity int) []LineItemWithUnitsInput {
	lineItems := make([]LineItemWithUnitsInput, 0, count)
	for range count {
		lineItems = append(lineItems, LineItemWithUnitsInput{
			LineItemInput: LineItemInput{
				Description: "item",
				TotalAmount: 100,
				Quantity:    quantity,
			},
		})
	}
	return lineItems
}
