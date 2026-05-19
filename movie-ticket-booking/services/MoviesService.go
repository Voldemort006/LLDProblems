package services

import "movie-ticket-booking/domains"

type MoviesService struct {
	Movies []*domains.Movies
}

func NewMoviesService() *MoviesService {
	return &MoviesService{
		Movies: make([]*domains.Movies, 0),
	}
}

func (ms *MoviesService) AddMovie(movie *domains.Movies) {
	ms.Movies = append(ms.Movies, movie)
}
