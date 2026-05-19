package repo

import (
	"fmt"
	"math/rand"
	"parking_lot/domains"
	"parking_lot/services/factory"
)

type SlotRepo struct {
	Slots map[int64]*domains.Slot
}

var vehicles = []factory.IVehicleFactory{
	&factory.MotorCycle{},
	&factory.Car{},
}

func NewSlotRepo() *SlotRepo {
	slots := make(map[int64]*domains.Slot)

	for _, vehicle := range vehicles {

		totalSlots := int(vehicle.TotalSlots())

		for i := 0; i < totalSlots; i++ {
			id := rand.Int63()

			slots[id] = &domains.Slot{
				Id:          id,
				IsAvailable: true,
				VehicleType: vehicle.GetVehicleType(),
				Floor:       rand.Int63() % 2,
			}
		}
	}

	return &SlotRepo{
		Slots: slots,
	}
}

func (s *SlotRepo) UpdateSlotStatus(slot *domains.Slot, status bool) error {
	err, slot := s.GetSlot(slot.Id)

	if err != nil {
		return err
	}

	slot.IsAvailable = status

	return nil
}

func (s *SlotRepo) GetSlot(slotNumber int64) (error, *domains.Slot) {
	if slot, ok := s.Slots[slotNumber]; ok {
		return nil, slot
	}

	return fmt.Errorf("invalid slot number: %d", slotNumber), nil
}
