package service

import (
	"design-hit-counter/domain"
	"design-hit-counter/repo"
	"fmt"
)

type ViewCountService struct {
	ViewCountRepo *repo.ViewCountRepo
	ViewCountCh   chan string
}

func NewViewCountService(viewCountRepo *repo.ViewCountRepo, viewCountCh chan string) *ViewCountService {
	return &ViewCountService{
		ViewCountRepo: viewCountRepo,
		ViewCountCh:   viewCountCh,
	}
}

func (vc *ViewCountService) GetAllViews() {
	for key, value := range vc.ViewCountRepo.ReadAll() {
		fmt.Printf("View counts for endpoint: %+v is: %+v\n", key, value)
	}
}

func (vc *ViewCountService) AddPageView(req *domain.ViewCountRequest) {
	vc.ViewCountCh <- req.Endpoint
}
