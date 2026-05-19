package services

import (
	"fmt"
	"parking_lot/domains"
	"parking_lot/repo"
	"parking_lot/services/factory"
	"sync"
)

type SlotService struct {
	SlotRepo    *repo.SlotRepo
	VacantSlots map[string]map[int64]*domains.Slot
	mu          sync.RWMutex
}

func NewSlotService() *SlotService {
	slotRepo := repo.NewSlotRepo()
	vacantSlots := make(map[string]map[int64]*domains.Slot)

	for _, slot := range slotRepo.Slots {
		if vacantSlots[slot.VehicleType] == nil {
			vacantSlots[slot.VehicleType] = make(map[int64]*domains.Slot)
		}
		vacantSlots[slot.VehicleType][slot.Id] = slot
	}

	return &SlotService{SlotRepo: slotRepo, VacantSlots: vacantSlots}
}

func (s *SlotService) FindVacantSlot(vehicleType factory.IVehicleFactory) (error, *domains.Slot) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, slot := range s.VacantSlots[vehicleType.GetVehicleType()] {
		if slot.IsAvailable == true {
			return nil, slot
		}
	}

	return fmt.Errorf("vacant slot not found for vehicle %+v", vehicleType), nil
}

func (s *SlotService) UpdateSlotStatus(vehicle factory.IVehicleFactory, slot *domains.Slot, val bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if val {
		s.VacantSlots[vehicle.GetVehicleType()][slot.Id] = slot
	} else {
		if err := s.RemoveFromVacantSlots(vehicle, slot); err != nil {
			return err
		}
	}

	return s.SlotRepo.UpdateSlotStatus(slot, val)
}

func (s *SlotService) RemoveFromVacantSlots(vehicle factory.IVehicleFactory, slot *domains.Slot) error {
	vehicleType := vehicle.GetVehicleType()

	if _, ok := s.VacantSlots[vehicleType]; !ok {
		return fmt.Errorf("vehicle type not found in vacant slots: %+v", vehicleType)
	}

	if _, ok := s.VacantSlots[vehicleType][slot.Id]; !ok {
		return fmt.Errorf("slot.Id not found in vacant slots %+v", slot)
	}

	delete(s.VacantSlots[vehicleType], slot.Id)

	return nil
}
