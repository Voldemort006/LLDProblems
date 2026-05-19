package service

import (
	"design-hit-counter/repo"
)

type ViewCountConsumer struct {
	viewCountCh   chan string
	ViewCountRepo *repo.ViewCountRepo
	Workers       int
}

func NewViewCountConsumer(viewCountRepo *repo.ViewCountRepo, viewCountCh chan string, workers int) *ViewCountConsumer {
	return &ViewCountConsumer{
		viewCountCh:   viewCountCh,
		ViewCountRepo: viewCountRepo,
		Workers:       workers,
	}
}

func (pb *ViewCountConsumer) Consume() {
	for i := 1; i <= pb.Workers; i++ {
		go func() {
			for endpoint := range pb.viewCountCh {
				pb.ViewCountRepo.IncrementCounter(endpoint)
			}
		}()
	}
}
