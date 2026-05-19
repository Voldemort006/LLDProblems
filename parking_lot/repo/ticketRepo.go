package repo

import (
	"fmt"
	"parking_lot/domains"
)

type TicketRepo struct {
	Tickets map[int64]*domains.Ticket
}

func NewTicketRepo() *TicketRepo {
	return &TicketRepo{
		Tickets: make(map[int64]*domains.Ticket),
	}
}

func (repo *TicketRepo) InsertTicket(ticket *domains.Ticket) *domains.Ticket {
	repo.Tickets[ticket.Id] = ticket

	return ticket
}

func (repo *TicketRepo) GetTicket(id int64) (error, *domains.Ticket) {
	if ticket, ok := repo.Tickets[id]; ok {
		return nil, ticket
	}

	return fmt.Errorf("invalid ticket number: %d", id), nil
}

func (repo *TicketRepo) UpdatePrice(ticket *domains.Ticket, price float64) error {
	err, ticket := repo.GetTicket(ticket.Id)

	if err != nil {
		return err
	}

	ticket.TotalPrice = price

	return nil
}
