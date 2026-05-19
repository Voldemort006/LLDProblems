package services

import (
	"fmt"
	"math/rand"
	"movie-ticket-booking/domains"
)

type BookingsService struct {
	Bookings []*domains.Bookings
}

func NewBookingsService() *BookingsService {
	return &BookingsService{
		Bookings: make([]*domains.Bookings, 0),
	}
}

func (b *BookingsService) FindBooking(booking *domains.Bookings) bool {
	for _, book := range b.Bookings {
		if book.Id == booking.Id {
			return true
		}
	}

	return false
}

func (b *BookingsService) AddBooking(show *domains.Shows, theatre *domains.Theatres, seats []*domains.Seats, userId string) (error, *domains.Bookings) {
	totalCost := 0.0

	for _, seat := range seats {
		totalCost += seat.Price
	}

	newBooking := &domains.Bookings{
		Id:        rand.Int63(),
		Show:      show,
		Seats:     seats,
		UserId:    userId,
		Theatre:   theatre,
		TotalCost: totalCost,
	}

	b.Bookings = append(b.Bookings, newBooking)

	return nil, newBooking
}

func (b *BookingsService) RemoveBooking(booking *domains.Bookings) error {
	indexToRemove := -1

	for i, b := range b.Bookings {
		if b.Id == booking.Id {
			indexToRemove = i
			break
		}
	}

	if indexToRemove == -1 {
		return fmt.Errorf("booking with id: %+v not found", booking.Id)
	}

	b.Bookings[indexToRemove] = b.Bookings[len(b.Bookings)-1]
	b.Bookings = b.Bookings[:len(b.Bookings)-1]

	return nil
}
