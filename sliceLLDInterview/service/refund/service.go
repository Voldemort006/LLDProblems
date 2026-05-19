package refund

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sliceLLDInterview/domain"
	"sliceLLDInterview/service/event"
	"sliceLLDInterview/service/order"
	"sliceLLDInterview/utils"
)

type Service struct {
	mutex             sync.RWMutex
	refunds           map[string]*domain.Refund
	refundUnitService *UnitService
	orderService      *order.Service
	eventService      *event.Service
}

func NewService(
	refundUnitService *UnitService,
	orderService *order.Service,
	eventService *event.Service,
) *Service {
	return &Service{
		refunds:           make(map[string]*domain.Refund),
		refundUnitService: refundUnitService,
		orderService:      orderService,
		eventService:      eventService,
	}
}

func (refundService *Service) Save(
	userID string,
	orderID string,
	refundUnitInputs []UnitInput,
	createdBy string,
) (*domain.Refund, error) {
	existingOrder, err := refundService.orderService.Get(orderID)
	if err != nil {
		return nil, err
	}
	if existingOrder.Status != utils.OrderStatusDelivered {
		return nil, fmt.Errorf("refund can only be placed on a DELIVERED order, current status: %s", existingOrder.Status)
	}

	now := time.Now()
	refund := &domain.Refund{
		ID:      uuid.NewString(),
		UserID:  userID,
		OrderID: orderID,
		Metadata: domain.AuditMetadata{
			CreatedAt: now,
			UpdatedAt: now,
			CreatedBy: createdBy,
			UpdatedBy: createdBy,
		},
	}

	// TODO: validate if the units that we want to refund are present in order or not
	// Is this intent already saved or not

	refundUnits := make([]*domain.RefundUnit, 0, len(refundUnitInputs))
	for _, refundUnitInput := range refundUnitInputs {
		refundUnits = append(refundUnits, refundService.refundUnitService.Save(refund.ID, refundUnitInput, createdBy))
	}
	refund.RefundUnits = refundUnits

	refundService.mutex.Lock()
	refundService.refunds[refund.ID] = refund
	refundService.mutex.Unlock()

	refundService.publishRefundPlacedEvent(refund)

	if _, err := refundService.orderService.UpdateStatus(orderID, utils.OrderStatusReturned, createdBy); err != nil {
		return nil, fmt.Errorf("failed to mark order %s as RETURNED after refund: %w", orderID, err)
	}

	return refund, nil
}

func (refundService *Service) publishRefundPlacedEvent(refund *domain.Refund) {
	if refundService.eventService == nil {
		return
	}
	refundService.eventService.Publish(event.PublishInput{
		Type: utils.EventTypeRefundPlaced,
		Payload: map[string]any{
			"refundID":  refund.ID,
			"orderID":   refund.OrderID,
			"userID":    refund.UserID,
			"createdBy": refund.Metadata.CreatedBy,
			"createdAt": refund.Metadata.CreatedAt,
		},
	})
}

func (refundService *Service) Get(refundID string) (*domain.Refund, error) {
	refundService.mutex.RLock()
	defer refundService.mutex.RUnlock()

	refund, exists := refundService.refunds[refundID]
	if !exists {
		return nil, fmt.Errorf("refund %s not found", refundID)
	}
	return refund, nil
}

func (refundService *Service) ListByOrder(orderID string) []*domain.Refund {
	refundService.mutex.RLock()
	defer refundService.mutex.RUnlock()

	refunds := make([]*domain.Refund, 0)
	for _, refund := range refundService.refunds {
		if refund.OrderID == orderID {
			refunds = append(refunds, refund)
		}
	}
	return refunds
}
