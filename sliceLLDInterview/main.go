package main

import (
	"fmt"
	"log"
	"time"

	"github.com/davecgh/go-spew/spew"

	"sliceLLDInterview/domain"
	"sliceLLDInterview/orchestrator"
	"sliceLLDInterview/service/order"
	"sliceLLDInterview/service/refund"
	"sliceLLDInterview/utils"
)

const (
	orderStatusPollInterval = 10 * time.Millisecond
	orderStatusPollTimeout  = 2 * time.Second

	// maxRefundableOrderAttempts caps how many orders we're willing to create
	// while trying to land on the happy path (since the orchestrator routes
	// ~30% of orders down the failure path).
	maxRefundableOrderAttempts = 10

	// maxFailedOrderAttempts caps how many orders we're willing to create
	// while trying to land on the failure path.
	maxFailedOrderAttempts = 10

	// failurePathDemoOrderCount is the sample size used to observe the
	// happy/failure path split in runFailureTransitionTestCase.
	failurePathDemoOrderCount = 20
)

func main() {
	orderOrchestrator := orchestrator.GetOrderOrchestrator()

	runCreateOrderTestCase(orderOrchestrator)
	runPlaceRefundTestCase(orderOrchestrator)
	runFailureTransitionTestCase(orderOrchestrator)
	runRefundOnFailedOrderTestCase(orderOrchestrator)
	runOrderValidationFailureTestCase(orderOrchestrator)
	runEventLogTestCase(orderOrchestrator)
}

// runOrderValidationFailureTestCase verifies that OrderValidator rejects
// placement requests that violate the line item count cap or the per-line-item
// quantity cap. Both sub-cases expect CreateOrder to surface an error.
func runOrderValidationFailureTestCase(orderOrchestrator *orchestrator.OrderOrchestrator) {
	fmt.Println("=== Test Case 6: Order placement validation failures ===")

	tooManyLineItemsOrder, err := orderOrchestrator.CreateOrder(orchestrator.CreateOrderInput{
		UserID:       "user-validation",
		Instructions: map[string]any{},
		CreatedBy:    "user-validation",
		LineItems:    buildLineItemsWithQuantityOne(11),
	})
	if err == nil {
		log.Fatalf("[ERROR] expected validation error for 11 line items, but order was created: %+v",
			tooManyLineItemsOrder)
	}
	fmt.Printf("Correctly rejected order with 11 line items: %v\n", err)

	oversizedLineItemOrder, err := orderOrchestrator.CreateOrder(orchestrator.CreateOrderInput{
		UserID:       "user-validation",
		Instructions: map[string]any{},
		CreatedBy:    "user-validation",
		LineItems: []order.LineItemWithUnitsInput{
			{
				LineItemInput: order.LineItemInput{
					Description: "Bulk Headphones",
					TotalAmount: 54989,
					Quantity:    11,
				},
				Units: []order.UnitInput{
					{VariantID: "variant-black", Amount: 4999, Tax: 499},
				},
			},
		},
	})
	if err == nil {
		log.Fatalf("[ERROR] expected validation error for line item quantity 11, but order was created: %+v",
			oversizedLineItemOrder)
	}
	fmt.Printf("Correctly rejected order with line item quantity 11: %v\n", err)
}

func buildLineItemsWithQuantityOne(count int) []order.LineItemWithUnitsInput {
	lineItems := make([]order.LineItemWithUnitsInput, 0, count)
	for lineItemIndex := range count {
		lineItems = append(lineItems, order.LineItemWithUnitsInput{
			LineItemInput: order.LineItemInput{
				Description: fmt.Sprintf("item-%d", lineItemIndex),
				TotalAmount: 100,
				Quantity:    1,
			},
			Units: []order.UnitInput{
				{VariantID: "variant-default", Amount: 100, Tax: 10},
			},
		})
	}
	return lineItems
}

// runRefundOnFailedOrderTestCase verifies that attempting to refund an order
// which terminated in FAILED is rejected by the refund service.
func runRefundOnFailedOrderTestCase(orderOrchestrator *orchestrator.OrderOrchestrator) {
	fmt.Println("=== Test Case 5: Refund on FAILED order should error ===")

	failedOrder, err := createOrderUntilFailed(orderOrchestrator)
	if err != nil {
		log.Fatalf("[ERROR] could not obtain a FAILED order: %v", err)
	}

	refund, err := orderOrchestrator.CreateRefund(orchestrator.CreateRefundInput{
		UserID:    failedOrder.UserID,
		OrderID:   failedOrder.ID,
		CreatedBy: failedOrder.UserID,
		RefundUnits: []refund.UnitInput{
			{VariantID: "variant-silver", RefundAmount: 9999, RefundTax: 999},
		},
	})
	if err == nil {
		log.Fatalf("[ERROR] expected refund on FAILED order %s to fail, but it succeeded: %+v",
			failedOrder.ID, refund)
	}

	fmt.Printf("Refund correctly rejected for FAILED order %s: %v\n", failedOrder.ID, err)
}

// runEventLogTestCase waits briefly for the event consumer to drain any events
// still in-flight on the buffered channel, then prints a compact summary of
// every event captured by the EventService.
func runEventLogTestCase(orderOrchestrator *orchestrator.OrderOrchestrator) {
	fmt.Println("=== Test Case 4: Event log ===")

	time.Sleep(50 * time.Millisecond)

	events := orderOrchestrator.EventService().List()
	fmt.Printf("Total events captured: %d\n", len(events))
	for _, event := range events {
		fmt.Printf("  id=%s type=%s payload=%v\n", event.ID, event.Type, event.Payload)
	}
}

func runCreateOrderTestCase(orderOrchestrator *orchestrator.OrderOrchestrator) {
	fmt.Println("=== Test Case 1: Create and fetch order ===")

	createdOrder, err := orderOrchestrator.CreateOrder(orchestrator.CreateOrderInput{
		UserID:       "user-123",
		Instructions: map[string]any{"gift_wrap": true},
		CreatedBy:    "user-123",
		LineItems: []order.LineItemWithUnitsInput{
			{
				LineItemInput: order.LineItemInput{
					Description: "Wireless Headphones",
					TotalAmount: 4999,
					Quantity:    1,
				},
				Units: []order.UnitInput{
					{VariantID: "variant-black", Amount: 4999, Tax: 499},
				},
			},
		},
	})
	if err != nil {
		log.Fatalf("[ERROR] failed to create order: %v", err)
	}
	orderID := createdOrder.ID

	fetchedOrder, err := orderOrchestrator.GetOrder(orderID)
	if err != nil {
		log.Fatalf("[ERROR] failed to fetch order %s: %v", orderID, err)
	}

	fmt.Println("Fetched order details:")
	spew.Dump(fetchedOrder)
}

func runPlaceRefundTestCase(orderOrchestrator *orchestrator.OrderOrchestrator) {
	fmt.Println("=== Test Case 2: Place refund on delivered order ===")

	deliveredOrder, err := createOrderUntilDelivered(orderOrchestrator)
	if err != nil {
		log.Fatalf("[ERROR] could not obtain a DELIVERED order for refund: %v", err)
	}

	refund, err := orderOrchestrator.CreateRefund(orchestrator.CreateRefundInput{
		UserID:    deliveredOrder.UserID,
		OrderID:   deliveredOrder.ID,
		CreatedBy: deliveredOrder.UserID,
		RefundUnits: []refund.UnitInput{
			{VariantID: "variant-silver", RefundAmount: 9999, RefundTax: 999},
		},
	})
	if err != nil {
		log.Fatalf("[ERROR] failed to place refund for order %s: %v", deliveredOrder.ID, err)
	}

	fmt.Println("Placed refund details:")
	spew.Dump(refund)
}

// runFailureTransitionTestCase creates a batch of orders and observes how the
// orchestrator splits them between the happy (DELIVERED) and failure (FAILED)
// paths. It dumps one sample order from each terminal state (when available).
func runFailureTransitionTestCase(orderOrchestrator *orchestrator.OrderOrchestrator) {
	fmt.Println("=== Test Case 3: Random happy/failure order transitions ===")

	deliveredCount, failedCount := 0, 0
	var deliveredSample, failedSample *domain.Order

	for range failurePathDemoOrderCount {
		createdOrder, err := orderOrchestrator.CreateOrder(buildSmartWatchOrderInput("user-789"))
		if err != nil {
			log.Printf("[WARN] failed to create order: %v", err)
			continue
		}

		terminalOrder, err := waitForTerminalOrderStatus(orderOrchestrator, createdOrder.ID)
		if err != nil {
			log.Printf("[WARN] order %s did not reach a terminal status: %v", createdOrder.ID, err)
			continue
		}

		switch terminalOrder.Status {
		case utils.OrderStatusDelivered:
			deliveredCount++
			if deliveredSample == nil {
				deliveredSample = terminalOrder
			}
		case utils.OrderStatusFailed:
			failedCount++
			if failedSample == nil {
				failedSample = terminalOrder
			}
		}
	}

	fmt.Printf("Summary over %d orders: delivered=%d failed=%d\n",
		failurePathDemoOrderCount, deliveredCount, failedCount)

	if failedSample == nil {
		log.Println("[WARN] no failed orders observed in this run; re-run to see the failure path")
		return
	}

	fmt.Println("Sample FAILED order details:")
	spew.Dump(failedSample)
}

func waitForOrderStatus(
	orderOrchestrator *orchestrator.OrderOrchestrator,
	orderID string,
	targetStatus utils.OrderStatus,
) (*domain.Order, error) {
	deadline := time.Now().Add(orderStatusPollTimeout)
	for time.Now().Before(deadline) {
		order, err := orderOrchestrator.GetOrder(orderID)
		if err != nil {
			return nil, err
		}
		if order.Status == targetStatus {
			return order, nil
		}
		time.Sleep(orderStatusPollInterval)
	}
	return nil, fmt.Errorf("timed out waiting for order %s to reach status %s", orderID, targetStatus)
}

// waitForTerminalOrderStatus blocks until the order reaches DELIVERED or FAILED,
// which are the two terminal states reachable from CreateOrder's happy/failure
// paths.
func waitForTerminalOrderStatus(
	orderOrchestrator *orchestrator.OrderOrchestrator,
	orderID string,
) (*domain.Order, error) {
	deadline := time.Now().Add(orderStatusPollTimeout)
	for time.Now().Before(deadline) {
		order, err := orderOrchestrator.GetOrder(orderID)
		if err != nil {
			return nil, err
		}
		if order.Status == utils.OrderStatusDelivered || order.Status == utils.OrderStatusFailed {
			return order, nil
		}
		time.Sleep(orderStatusPollInterval)
	}
	return nil, fmt.Errorf("timed out waiting for order %s to reach a terminal status", orderID)
}

// createOrderUntilDelivered retries CreateOrder until the orchestrator lands
// the order on the happy path. Needed because CreateOrder now routes ~30% of
// orders through the failure path.
func createOrderUntilDelivered(orderOrchestrator *orchestrator.OrderOrchestrator) (*domain.Order, error) {
	for attempt := 1; attempt <= maxRefundableOrderAttempts; attempt++ {
		createdOrder, err := orderOrchestrator.CreateOrder(buildSmartWatchOrderInput("user-456"))
		if err != nil {
			return nil, fmt.Errorf("attempt %d: failed to create order: %w", attempt, err)
		}

		terminalOrder, err := waitForTerminalOrderStatus(orderOrchestrator, createdOrder.ID)
		if err != nil {
			return nil, fmt.Errorf("attempt %d: %w", attempt, err)
		}
		if terminalOrder.Status == utils.OrderStatusDelivered {
			return terminalOrder, nil
		}
		log.Printf("[WARN] order %s ended up FAILED; retrying (attempt %d/%d)",
			terminalOrder.ID, attempt, maxRefundableOrderAttempts)
	}
	return nil, fmt.Errorf("exhausted %d attempts without a DELIVERED order", maxRefundableOrderAttempts)
}

// createOrderUntilFailed retries CreateOrder until the orchestrator lands the
// order on the failure path. Needed because CreateOrder only routes ~30% of
// orders through the failure path.
func createOrderUntilFailed(orderOrchestrator *orchestrator.OrderOrchestrator) (*domain.Order, error) {
	for attempt := 1; attempt <= maxFailedOrderAttempts; attempt++ {
		createdOrder, err := orderOrchestrator.CreateOrder(buildSmartWatchOrderInput("user-failed-refund"))
		if err != nil {
			return nil, fmt.Errorf("attempt %d: failed to create order: %w", attempt, err)
		}

		terminalOrder, err := waitForTerminalOrderStatus(orderOrchestrator, createdOrder.ID)
		if err != nil {
			return nil, fmt.Errorf("attempt %d: %w", attempt, err)
		}
		if terminalOrder.Status == utils.OrderStatusFailed {
			return terminalOrder, nil
		}
		log.Printf("[WARN] order %s ended up DELIVERED; retrying (attempt %d/%d)",
			terminalOrder.ID, attempt, maxFailedOrderAttempts)
	}
	return nil, fmt.Errorf("exhausted %d attempts without a FAILED order", maxFailedOrderAttempts)
}

func buildSmartWatchOrderInput(userID string) orchestrator.CreateOrderInput {
	return orchestrator.CreateOrderInput{
		UserID:       userID,
		Instructions: map[string]any{"gift_wrap": false},
		CreatedBy:    userID,
		LineItems: []order.LineItemWithUnitsInput{
			{
				LineItemInput: order.LineItemInput{
					Description: "Smart Watch",
					TotalAmount: 9999,
					Quantity:    1,
				},
				Units: []order.UnitInput{
					{VariantID: "variant-silver", Amount: 9999, Tax: 999},
				},
			},
		},
	}
}
