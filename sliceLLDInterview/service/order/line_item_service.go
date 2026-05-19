package order

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sliceLLDInterview/domain"
)

type LineItemService struct {
	mutex            sync.RWMutex
	orderLineItems   map[string]*domain.OrderLineItem
	orderUnitService *UnitService
}

func NewLineItemService(orderUnitService *UnitService) *LineItemService {
	return &LineItemService{
		orderLineItems:   make(map[string]*domain.OrderLineItem),
		orderUnitService: orderUnitService,
	}
}

func (orderLineItemService *LineItemService) Save(orderID string, input LineItemWithUnitsInput, createdBy string) *domain.OrderLineItem {
	now := time.Now()
	orderLineItem := &domain.OrderLineItem{
		ID:          uuid.NewString(),
		OrderID:     orderID,
		Description: input.Description,
		TotalAmount: input.TotalAmount,
		Quantity:    input.Quantity,
		Metadata: domain.AuditMetadata{
			CreatedAt: now,
			UpdatedAt: now,
			CreatedBy: createdBy,
			UpdatedBy: createdBy,
		},
	}

	orderUnits := make([]*domain.OrderUnit, 0, len(input.Units))
	for _, unitInput := range input.Units {
		orderUnits = append(orderUnits, orderLineItemService.orderUnitService.Save(orderLineItem.ID, unitInput, createdBy))
	}
	orderLineItem.OrderUnits = orderUnits

	orderLineItemService.mutex.Lock()
	defer orderLineItemService.mutex.Unlock()

	orderLineItemService.orderLineItems[orderLineItem.ID] = orderLineItem
	return orderLineItem
}

func (orderLineItemService *LineItemService) Get(orderLineItemID string) (*domain.OrderLineItem, error) {
	orderLineItemService.mutex.RLock()
	defer orderLineItemService.mutex.RUnlock()

	orderLineItem, exists := orderLineItemService.orderLineItems[orderLineItemID]
	if !exists {
		return nil, fmt.Errorf("order line item %s not found", orderLineItemID)
	}
	return orderLineItem, nil
}

func (orderLineItemService *LineItemService) ListByOrder(orderID string) []*domain.OrderLineItem {
	orderLineItemService.mutex.RLock()
	defer orderLineItemService.mutex.RUnlock()

	orderLineItems := make([]*domain.OrderLineItem, 0)
	for _, orderLineItem := range orderLineItemService.orderLineItems {
		if orderLineItem.OrderID == orderID {
			orderLineItems = append(orderLineItems, orderLineItem)
		}
	}
	return orderLineItems
}
