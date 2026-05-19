package utils

// OrderStatusTransitions encapsulates the valid state transitions for an order.
// The transition rules are derived from the order lifecycle:
// DRAFT -> PROCESSING -> PLACED -> CONFIRMED -> SHIPPED -> DELIVERED -> RETURNED,
// with CANCELLED reachable from CONFIRMED and FAILED reachable from PROCESSING/PLACED.
type OrderStatusTransitions struct {
	allowedTransitions map[OrderStatus]map[OrderStatus]bool
}

func NewOrderStatusTransitions() *OrderStatusTransitions {
	return &OrderStatusTransitions{
		allowedTransitions: map[OrderStatus]map[OrderStatus]bool{
			OrderStatusDraft: {
				OrderStatusProcessing: true,
			},
			OrderStatusProcessing: {
				OrderStatusPlaced: true,
				OrderStatusFailed: true,
			},
			OrderStatusPlaced: {
				OrderStatusConfirmed: true,
				OrderStatusFailed:    true,
			},
			OrderStatusConfirmed: {
				OrderStatusShipped:   true,
				OrderStatusCancelled: true,
			},
			OrderStatusShipped: {
				OrderStatusDelivered: true,
			},
			OrderStatusDelivered: {
				OrderStatusReturned: true,
			},
		},
	}
}

func (orderStatusTransitions *OrderStatusTransitions) IsTransitionAllowed(currentState, newState OrderStatus) bool {
	return orderStatusTransitions.allowedTransitions[currentState][newState]
}
