package services

import (
	"parking_lot/domains"
	"parking_lot/services/factory"
	"time"
)

type ParkingService struct {
	SlotService    *SlotService
	TicketService  *TicketService
	VehicleFactory factory.VehicleFactory
}

func NewParkingService() *ParkingService {
	return &ParkingService{
		SlotService:    NewSlotService(),
		TicketService:  NewTicketService(),
		VehicleFactory: factory.VehicleFactory{},
	}
}

func (s *ParkingService) ParkVehicle(userId int64, vehicleType string, vehicleNumber string) (error, *domains.Ticket) {
	vehicle, err := s.VehicleFactory.GetVehicleObject(vehicleType, vehicleNumber, userId)

	if err != nil {
		return err, nil
	}

	err, vacantSlot := s.SlotService.FindVacantSlot(vehicle)

	if err != nil {
		return err, nil
	}

	err = s.SlotService.UpdateSlotStatus(vehicle, vacantSlot, false)

	if err != nil {
		return err, nil
	}

	return nil, s.TicketService.CreateTicket(vacantSlot, time.Now().UnixMilli(), userId, vehicle)
}

func (s *ParkingService) UnparkVehicle(ticket *domains.Ticket) (error, float64) {
	slot := ticket.Slot

	err, totalPrice := s.TicketService.GetPrice(ticket)

	if err != nil {
		return err, -1
	}

	if s.SlotService.UpdateSlotStatus(ticket.Vehicle, slot, true) != nil {
		return err, -1
	}

	if s.TicketService.MarkPaid(ticket, totalPrice) != nil {
		return err, -1
	}

	return nil, ticket.TotalPrice
}
