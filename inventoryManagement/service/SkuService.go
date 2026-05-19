package service

import (
	"fmt"
	"inventoryManagement/domain"
)

type SkuService struct {
	SkuIdToSkuMap map[int]*SkuService
}

func NewSkuService() *SkuService {
	return &SkuService{
		SkuIdToSkuMap: map[int]*SkuService{},
	}
}

func (s *SkuService) CreateSku(sku *domain.SKU) error {
	if _, ok := s.SkuIdToSkuMap[sku.Id]; ok {
		return fmt.Errorf("sku with id %d already exists", sku.Id)
	}

	s.SkuIdToSkuMap[sku.Id] = s

	return nil
}

func (s *SkuService) AddUserSubscription(u *domain.User, sku *domain.SKU) error {
	if _, ok := s.SkuIdToSkuMap[sku.Id]; !ok {
		return fmt.Errorf("sku with id %d doesn't exists", sku.Id)
	}

	sku.SubscribedBy = append(sku.SubscribedBy, u)

	return nil
}
