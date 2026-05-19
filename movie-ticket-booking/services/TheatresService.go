package services

import (
	"fmt"
	"movie-ticket-booking/domains"
)

type TheatresService struct {
	Theatres []*domains.Theatres
}

func NewTheatresService() *TheatresService {
	return &TheatresService{
		Theatres: make([]*domains.Theatres, 0),
	}
}

func (ts *TheatresService) AddTheatres(theatre *domains.Theatres) {
	ts.Theatres = append(ts.Theatres, theatre)
}

func (ts *TheatresService) AddShowToTheatre(theatre *domains.Theatres, show *domains.Shows) error {
	found := false

	for _, t := range ts.Theatres {
		if t.Id == theatre.Id {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("the theatre with id: %+v does not exist", theatre.Id)
	}

	theatre.Shows = append(theatre.Shows, show)

	return nil
}
