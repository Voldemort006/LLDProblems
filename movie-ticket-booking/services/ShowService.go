package services

import (
	"movie-ticket-booking/constants"
	"movie-ticket-booking/domains"
)

type ShowService struct {
	Shows []*domains.Shows
}

func NewShowService() *ShowService {
	return &ShowService{
		Shows: make([]*domains.Shows, 0),
	}
}

func (ss *ShowService) MarkSeatsOccupied(show *domains.Shows, seats []*domains.Seats) {
	for _, seat := range seats {
		show.SeatStatus[seat] = constants.OCCUPIED
	}
}

func (ss *ShowService) MarkSeatsVacant(show *domains.Shows, seats []*domains.Seats) {
	for _, seat := range seats {
		show.SeatStatus[seat] = constants.VACANT
	}
}
