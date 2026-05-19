package refund

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sliceLLDInterview/domain"
)

type UnitService struct {
	mutex       sync.RWMutex
	refundUnits map[string]*domain.RefundUnit
}

func NewUnitService() *UnitService {
	return &UnitService{
		refundUnits: make(map[string]*domain.RefundUnit),
	}
}

func (refundUnitService *UnitService) Save(refundID string, input UnitInput, createdBy string) *domain.RefundUnit {
	now := time.Now()
	refundUnit := &domain.RefundUnit{
		ID:           uuid.NewString(),
		RefundID:     refundID,
		VariantID:    input.VariantID,
		RefundAmount: input.RefundAmount,
		RefundTax:    input.RefundTax,
		Metadata: domain.AuditMetadata{
			CreatedAt: now,
			UpdatedAt: now,
			CreatedBy: createdBy,
			UpdatedBy: createdBy,
		},
	}

	refundUnitService.mutex.Lock()
	defer refundUnitService.mutex.Unlock()

	refundUnitService.refundUnits[refundUnit.ID] = refundUnit
	return refundUnit
}

func (refundUnitService *UnitService) Get(refundUnitID string) (*domain.RefundUnit, error) {
	refundUnitService.mutex.RLock()
	defer refundUnitService.mutex.RUnlock()

	refundUnit, exists := refundUnitService.refundUnits[refundUnitID]
	if !exists {
		return nil, fmt.Errorf("refund unit %s not found", refundUnitID)
	}
	return refundUnit, nil
}

func (refundUnitService *UnitService) ListByRefund(refundID string) []*domain.RefundUnit {
	refundUnitService.mutex.RLock()
	defer refundUnitService.mutex.RUnlock()

	refundUnits := make([]*domain.RefundUnit, 0)
	for _, refundUnit := range refundUnitService.refundUnits {
		if refundUnit.RefundID == refundID {
			refundUnits = append(refundUnits, refundUnit)
		}
	}
	return refundUnits
}
