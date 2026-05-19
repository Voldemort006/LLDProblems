package orchestrator

import (
	"log"
	"math/rand"
	"sync"

	"sliceLLDInterview/domain"
	"sliceLLDInterview/service/event"
	"sliceLLDInterview/service/notification"
	"sliceLLDInterview/service/order"
	"sliceLLDInterview/service/refund"
	"sliceLLDInterview/utils"
)

type CreateOrderInput struct {
	UserID       string
	Instructions map[string]any
	LineItems    []order.LineItemWithUnitsInput
	CreatedBy    string
}

type CreateRefundInput struct {
	UserID      string
	OrderID     string
	RefundUnits []refund.UnitInput
	CreatedBy   string
}

// orderStatusTransitionEvent is the unit of work consumed by the orchestrator's
// internal state-transition worker.
type orderStatusTransitionEvent struct {
	orderID   string
	newStatus utils.OrderStatus
	updatedBy string
}

const (
	orderStatusTransitionChanBuffer = 128

	// happyPathProbability is the chance that a freshly-created order is
	// routed through the happy-path transitions. The remaining probability
	// mass routes the order through the failure path. This is a placeholder
	// stand-in for real upstream signals (payment/inventory/etc.).
	happyPathProbability = 0.7
)

// happyPathOrderStatuses is the sequential list of transitions applied to a
// freshly-created order when nothing goes wrong.
var happyPathOrderStatuses = []utils.OrderStatus{
	utils.OrderStatusProcessing,
	utils.OrderStatusPlaced,
	utils.OrderStatusConfirmed,
	utils.OrderStatusShipped,
	utils.OrderStatusDelivered,
}

// failurePathOrderStatuses is the sequential list of transitions applied when
// an order cannot be placed successfully. The order moves into PROCESSING and
// then terminates in FAILED.
var failurePathOrderStatuses = []utils.OrderStatus{
	utils.OrderStatusProcessing,
	utils.OrderStatusFailed,
}

type OrderOrchestrator struct {
	orderService              *order.Service
	refundService             *refund.Service
	eventService              *event.Service
	notificationService       *notification.Service
	orderStatusTransitionChan chan orderStatusTransitionEvent
}

var (
	orderOrchestratorInstance *OrderOrchestrator
	orderOrchestratorOnce     sync.Once
)

func GetOrderOrchestrator() *OrderOrchestrator {
	orderOrchestratorOnce.Do(func() {
		eventService := event.NewService()
		orderUnitService := order.NewUnitService()
		orderLineItemService := order.NewLineItemService(orderUnitService)
		orderService := order.NewService(orderLineItemService, eventService)
		refundUnitService := refund.NewUnitService()
		refundService := refund.NewService(refundUnitService, orderService, eventService)
		notificationService := notification.NewService(notification.NewPrintToLogService())
		orderOrchestratorInstance = &OrderOrchestrator{
			orderService:              orderService,
			refundService:             refundService,
			eventService:              eventService,
			notificationService:       notificationService,
			orderStatusTransitionChan: make(chan orderStatusTransitionEvent, orderStatusTransitionChanBuffer),
		}
		// This should be done in main.go to avoid tight coupling
		go orderOrchestratorInstance.processOrderStatusTransitions()
	})
	return orderOrchestratorInstance
}

func (orderOrchestrator *OrderOrchestrator) EventService() *event.Service {
	return orderOrchestrator.eventService
}

func (orderOrchestrator *OrderOrchestrator) CreateOrder(input CreateOrderInput) (*domain.Order, error) {
	createdOrder, err := orderOrchestrator.orderService.Save(
		input.UserID,
		input.Instructions,
		input.LineItems,
		input.CreatedBy,
	)
	if err != nil {
		log.Printf("[ERROR] create order failed: userID=%s err=%v", input.UserID, err)
		return nil, err
	}
	if shouldTakeHappyPath() {
		orderOrchestrator.enqueueHappyPathTransitions(createdOrder.ID, input.CreatedBy)
	} else {
		log.Printf("[WARN] order routed through failure path: orderID=%s", createdOrder.ID)
		orderOrchestrator.enqueueFailurePathTransitions(createdOrder.ID, input.CreatedBy)
	}
	return createdOrder, nil
}

func (orderOrchestrator *OrderOrchestrator) GetOrder(orderID string) (*domain.Order, error) {
	return orderOrchestrator.orderService.Get(orderID)
}

func (orderOrchestrator *OrderOrchestrator) CreateRefund(input CreateRefundInput) (*domain.Refund, error) {
	return orderOrchestrator.refundService.Save(
		input.UserID,
		input.OrderID,
		input.RefundUnits,
		input.CreatedBy,
	)
}

func (orderOrchestrator *OrderOrchestrator) enqueueHappyPathTransitions(orderID, updatedBy string) {
	orderOrchestrator.enqueueOrderStatusTransitions(orderID, updatedBy, happyPathOrderStatuses)
}

func (orderOrchestrator *OrderOrchestrator) enqueueFailurePathTransitions(orderID, updatedBy string) {
	orderOrchestrator.enqueueOrderStatusTransitions(orderID, updatedBy, failurePathOrderStatuses)
}

func (orderOrchestrator *OrderOrchestrator) enqueueOrderStatusTransitions(
	orderID string,
	updatedBy string,
	statusesToApply []utils.OrderStatus,
) {
	for _, nextStatus := range statusesToApply {
		orderOrchestrator.orderStatusTransitionChan <- orderStatusTransitionEvent{
			orderID:   orderID,
			newStatus: nextStatus,
			updatedBy: updatedBy,
		}
	}
}

func shouldTakeHappyPath() bool {
	return rand.Float64() < happyPathProbability
}

// TODO: this can be in separate class. Not a job of order orchestrator
// processOrderStatusTransitions is the single consumer of orderStatusTransitionChan.
// Keeping a single consumer guarantees events for a given order are applied in the
// order they were enqueued, which is required by the state-machine guards.
func (orderOrchestrator *OrderOrchestrator) processOrderStatusTransitions() {
	for transitionEvent := range orderOrchestrator.orderStatusTransitionChan {
		updatedOrder, err := orderOrchestrator.orderService.UpdateStatus(
			transitionEvent.orderID,
			transitionEvent.newStatus,
			transitionEvent.updatedBy,
		)
		if err != nil {
			log.Printf("[ERROR] order state transition failed: orderID=%s targetStatus=%s err=%v",
				transitionEvent.orderID, transitionEvent.newStatus, err)
			continue
		}
		log.Printf("[INFO] order state transitioned: orderID=%s status=%s",
			updatedOrder.ID, updatedOrder.Status)

		if err := orderOrchestrator.notificationService.NotifyOrderStatus(updatedOrder); err != nil {
			log.Printf("[WARN] failed to send order status notification: orderID=%s status=%s err=%v",
				updatedOrder.ID, updatedOrder.Status, err)
		}
	}
}
