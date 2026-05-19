package services

import (
	"fmt"
	"movie-ticket-booking/constants"
	"movie-ticket-booking/domains"
)

type MovieBookingOrchestrator struct {
	MovieByMovieName map[string][]*domains.Theatres
	TheatresByCity   map[string][]*domains.Theatres
	MoviesService    *MoviesService
	TheatresService  *TheatresService
	BookingsService  *BookingsService
	ShowService      *ShowService
}

func NewMovieBookingOrchestrator(moviesService *MoviesService, theatreService *TheatresService,
	bookingService *BookingsService, showService *ShowService) *MovieBookingOrchestrator {
	return &MovieBookingOrchestrator{
		MovieByMovieName: make(map[string][]*domains.Theatres),
		MoviesService:    moviesService,
		TheatresService:  theatreService,
		BookingsService:  bookingService,
		ShowService:      showService,
	}
}

func (mbo *MovieBookingOrchestrator) FindTheatreByCity(city string) []*domains.Theatres {
	return mbo.MovieByMovieName[city]
}

func (mbo *MovieBookingOrchestrator) FindMovieByMovieName(name string) []*domains.Shows {
	if name == "" {
		return []*domains.Shows{}
	}

	var result []*domains.Shows

	for _, theatre := range mbo.TheatresService.Theatres {
		for _, show := range theatre.Shows {
			if show.Movie.Name == name {
				result = append(result, show)
			}
		}
	}

	return result
}

func (mbo *MovieBookingOrchestrator) AddTheatre(theatre *domains.Theatres) {
	mbo.TheatresService.AddTheatres(theatre)
}

func (mbo *MovieBookingOrchestrator) AddShowToTheatre(theatre *domains.Theatres, show *domains.Shows) error {
	mbo.MoviesService.AddMovie(show.Movie)

	found := false

	for _, s := range theatre.Screens {
		if s.Id == show.Screen.Id {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("given theatre doesn't have the provided screen")
	}

	found = false

	for _, s := range theatre.Shows {
		if s.From == show.From && s.To == show.To && s.Screen.Id == show.Screen.Id {
			return fmt.Errorf("conflicting show on the given screen")
		}
	}

	err := mbo.TheatresService.AddShowToTheatre(theatre, show)

	if err != nil {
		return err
	}

	return nil
}

func (mbo *MovieBookingOrchestrator) CreateBooking(userId string, seats []*domains.Seats,
	show *domains.Shows, theatre *domains.Theatres) (error, *domains.Bookings) {
	found := false

	for _, s := range theatre.Shows {
		if s.Id == show.Id {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("given show doesn't exist in the provided theatre"), nil
	}

	for _, seat := range seats {
		if _, ok := show.SeatStatus[seat]; !ok {
			return fmt.Errorf("seat %+v doesn't exist in the provided show", seat), nil
		}

		if show.SeatStatus[seat] != constants.VACANT {
			return fmt.Errorf("seat %+v is not vacant in the provided show", seat), nil
		}
	}

	mbo.ShowService.MarkSeatsOccupied(show, seats)

	err, booking := mbo.BookingsService.AddBooking(show, theatre, seats, userId)

	if err != nil {
		return err, nil
	}

	return nil, booking
}

func (mbo *MovieBookingOrchestrator) CancelBooking(booking *domains.Bookings) error {
	if mbo.BookingsService.FindBooking(booking) == false {
		return fmt.Errorf("booking doesn't exist")
	}

	mbo.ShowService.MarkSeatsVacant(booking.Show, booking.Seats)

	err := mbo.BookingsService.RemoveBooking(booking)

	if err != nil {
		return err
	}

	return nil
}
