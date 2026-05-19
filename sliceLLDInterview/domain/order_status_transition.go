package domain

import (
	"time"

	"sliceLLDInterview/utils"
)

// OrderStatusTransition captures a single temporal step in an order's lifecycle.
// It records where the order moved from/to, when the move happened and who triggered it.
type OrderStatusTransition struct {
	ID             string
	OrderID        string
	FromStatus     utils.OrderStatus
	ToStatus       utils.OrderStatus
	TransitionedAt time.Time
	TransitionedBy string
}
