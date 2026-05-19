package services

import (
	"math/rand"
	"parking_lot/domains"
	"parking_lot/repo"
	"parking_lot/services/factory"
	"time"
)

type TicketService struct {
	TicketRepo *repo.TicketRepo
}

func NewTicketService() *TicketService {
	return &TicketService{TicketRepo: repo.NewTicketRepo()}
}

func (s *TicketService) CreateTicket(slot *domains.Slot, entryTime int64, userId int64, vehicleType factory.IVehicleFactory) *domains.Ticket {
	return s.TicketRepo.InsertTicket(&domains.Ticket{
		Id:        rand.Int63(),
		Slot:      slot,
		EntryTime: entryTime,
		UserId:    userId,
		Vehicle:   vehicleType,
	})
}

func (s *TicketService) GetPrice(ticket *domains.Ticket) (error, float64) {
	err, ticket := s.TicketRepo.GetTicket(ticket.Id)

	if err != nil {
		return err, -1
	}

	return nil, max(1.0, float64(time.Now().UnixMilli()-ticket.EntryTime)) * ticket.Vehicle.GetVehicleParkCost()
}

func (s *TicketService) MarkPaid(ticket *domains.Ticket, price float64) error {
	return s.TicketRepo.UpdatePrice(ticket, price)
}
