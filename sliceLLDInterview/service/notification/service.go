package notification

import (
	"fmt"

	"sliceLLDInterview/domain"
	"sliceLLDInterview/utils"
)

// orderStatusesRequiringNotification enumerates the order statuses that
// currently trigger a user-facing notification. Keeping this as a set makes
// the policy explicit and membership checks O(1).
var orderStatusesRequiringNotification = map[utils.OrderStatus]struct{}{
	utils.OrderStatusConfirmed: {},
	utils.OrderStatusFailed:    {},
}

// Service decides which domain events deserve a notification and delegates
// the actual delivery to an injected Strategy. This separation keeps policy
// (when to notify) independent of mechanism (how to notify), so strategies
// can be swapped without changing business rules.
type Service struct {
	strategy Strategy
}

func NewService(strategy Strategy) *Service {
	return &Service{strategy: strategy}
}

// NotifyOrderStatus sends a notification if the order's current status is one
// that we notify on. Statuses outside the allow-list are a no-op.
func (notificationService *Service) NotifyOrderStatus(order *domain.Order) error {
	if _, shouldNotify := orderStatusesRequiringNotification[order.Status]; !shouldNotify {
		return nil
	}
	return notificationService.strategy.SendNotification(Notification{
		RecipientUserID: order.UserID,
		Subject:         fmt.Sprintf("Order %s is now %s", order.ID, order.Status),
		Body:            fmt.Sprintf("Your order %s has transitioned to %s.", order.ID, order.Status),
	})
}
