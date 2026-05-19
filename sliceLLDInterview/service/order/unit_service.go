package order

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sliceLLDInterview/domain"
)

type UnitService struct {
	mutex      sync.RWMutex
	orderUnits map[string]*domain.OrderUnit
}

func NewUnitService() *UnitService {
	return &UnitService{
		orderUnits: make(map[string]*domain.OrderUnit),
	}
}

func (orderUnitService *UnitService) Save(orderLineItemID string, input UnitInput, createdBy string) *domain.OrderUnit {
	now := time.Now()
	orderUnit := &domain.OrderUnit{
		ID:              uuid.NewString(),
		OrderLineItemID: orderLineItemID,
		VariantID:       input.VariantID,
		Amount:          input.Amount,
		Tax:             input.Tax,
		Metadata: domain.AuditMetadata{
			CreatedAt: now,
			UpdatedAt: now,
			CreatedBy: createdBy,
			UpdatedBy: createdBy,
		},
	}

	orderUnitService.mutex.Lock()
	defer orderUnitService.mutex.Unlock()

	orderUnitService.orderUnits[orderUnit.ID] = orderUnit
	return orderUnit
}

func (orderUnitService *UnitService) Get(orderUnitID string) (*domain.OrderUnit, error) {
	orderUnitService.mutex.RLock()
	defer orderUnitService.mutex.RUnlock()

	orderUnit, exists := orderUnitService.orderUnits[orderUnitID]
	if !exists {
		return nil, fmt.Errorf("order unit %s not found", orderUnitID)
	}
	return orderUnit, nil
}

func (orderUnitService *UnitService) ListByLineItem(orderLineItemID string) []*domain.OrderUnit {
	orderUnitService.mutex.RLock()
	defer orderUnitService.mutex.RUnlock()

	orderUnits := make([]*domain.OrderUnit, 0)
	for _, orderUnit := range orderUnitService.orderUnits {
		if orderUnit.OrderLineItemID == orderLineItemID {
			orderUnits = append(orderUnits, orderUnit)
		}
	}
	return orderUnits
}
