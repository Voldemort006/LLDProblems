package order

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sliceLLDInterview/domain"
	"sliceLLDInterview/service/event"
	"sliceLLDInterview/utils"
)

type Service struct {
	mutex                  sync.RWMutex
	orders                 map[string]*domain.Order
	orderLineItemService   *LineItemService
	orderStatusTransitions *utils.OrderStatusTransitions
	eventService           *event.Service
	orderValidator         *OrderValidator
}

func NewService(orderLineItemService *LineItemService, eventService *event.Service) *Service {
	return &Service{
		orders:                 make(map[string]*domain.Order),
		orderLineItemService:   orderLineItemService,
		orderStatusTransitions: utils.NewOrderStatusTransitions(),
		eventService:           eventService,
		orderValidator:         NewOrderValidator(),
	}
}

func (orderService *Service) Save(
	userID string,
	instructions map[string]any,
	lineItems []LineItemWithUnitsInput,
	createdBy string,
) (*domain.Order, error) {
	if err := orderService.orderValidator.ValidateOrderPlacement(lineItems); err != nil {
		return nil, fmt.Errorf("order placement validation failed: %w", err)
	}

	now := time.Now()
	order := &domain.Order{
		ID:               uuid.NewString(),
		UserID:           userID,
		Status:           utils.OrderStatusDraft,
		Instructions:     instructions,
		PaymentCollected: false,
		Metadata: domain.AuditMetadata{
			CreatedAt: now,
			UpdatedAt: now,
			CreatedBy: createdBy,
			UpdatedBy: createdBy,
		},
		StatusTransitions: []*domain.OrderStatusTransition{
			{
				ID:             uuid.NewString(),
				FromStatus:     "",
				ToStatus:       utils.OrderStatusDraft,
				TransitionedAt: now,
				TransitionedBy: createdBy,
			},
		},
	}
	order.StatusTransitions[0].OrderID = order.ID

	orderLineItems := make([]*domain.OrderLineItem, 0, len(lineItems))
	for _, lineItemInput := range lineItems {
		orderLineItems = append(orderLineItems, orderService.orderLineItemService.Save(order.ID, lineItemInput, createdBy))
	}
	order.OrderLineItems = orderLineItems

	orderService.mutex.Lock()
	orderService.orders[order.ID] = order
	orderService.mutex.Unlock()

	orderService.publishStatusTransitionEvent(order, "", utils.OrderStatusDraft, createdBy, now)
	return order, nil
}

func (orderService *Service) Get(orderID string) (*domain.Order, error) {
	orderService.mutex.RLock()
	defer orderService.mutex.RUnlock()

	order, exists := orderService.orders[orderID]
	if !exists {
		return nil, fmt.Errorf("order %s not found", orderID)
	}
	return order, nil
}

func (orderService *Service) UpdateStatus(orderID string, newStatus utils.OrderStatus, updatedBy string) (*domain.Order, error) {
	orderService.mutex.Lock()

	order, exists := orderService.orders[orderID]
	if !exists {
		orderService.mutex.Unlock()
		return nil, fmt.Errorf("order %s not found", orderID)
	}

	if !orderService.orderStatusTransitions.IsTransitionAllowed(order.Status, newStatus) {
		orderService.mutex.Unlock()
		return nil, fmt.Errorf("invalid status transition from %s to %s for order %s", order.Status, newStatus, orderID)
	}

	now := time.Now()
	previousStatus := order.Status
	order.StatusTransitions = append(order.StatusTransitions, &domain.OrderStatusTransition{
		ID:             uuid.NewString(),
		OrderID:        order.ID,
		FromStatus:     previousStatus,
		ToStatus:       newStatus,
		TransitionedAt: now,
		TransitionedBy: updatedBy,
	})
	order.Status = newStatus
	order.Metadata.UpdatedAt = now
	order.Metadata.UpdatedBy = updatedBy
	orderService.mutex.Unlock()

	orderService.publishStatusTransitionEvent(order, previousStatus, newStatus, updatedBy, now)
	return order, nil
}

func (orderService *Service) publishStatusTransitionEvent(
	order *domain.Order,
	fromStatus utils.OrderStatus,
	toStatus utils.OrderStatus,
	transitionedBy string,
	transitionedAt time.Time,
) {
	if orderService.eventService == nil {
		return
	}
	orderService.eventService.Publish(event.PublishInput{
		Type: utils.EventTypeOrderStatusTransitioned,
		Payload: map[string]any{
			"orderID":        order.ID,
			"userID":         order.UserID,
			"fromStatus":     fromStatus,
			"toStatus":       toStatus,
			"transitionedBy": transitionedBy,
			"transitionedAt": transitionedAt,
		},
	})
}
