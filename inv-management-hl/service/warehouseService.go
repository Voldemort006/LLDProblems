package service

import (
	"fmt"
	"inv-management-hl/domain"
)

type WarehouseService struct {
	Id                 string
	ProductsInventory  map[string]int
	AlertsConfigs      map[string]*domain.AlertConfig
	AlertConfigService *AlertConfigService
}

func NewWarehouseService(id string, alertConfigService *AlertConfigService) *WarehouseService {
	return &WarehouseService{
		Id:                 fmt.Sprintf("warehouse-%s", id),
		ProductsInventory:  make(map[string]int),
		AlertsConfigs:      make(map[string]*domain.AlertConfig),
		AlertConfigService: alertConfigService,
	}
}

//func (ws *WarehouseService) AddProduct(warehouseId, productId string, qty int) error {
//
//}
//
//func (ws *WarehouseService) RemoveProduct(warehouseId, productId string, qty int) error {
//	ws.AlertsConfigs[productId].Listener.ReceiveAlert()
//}
//
//func (ws *WarehouseService) AddAlertToProduct(productId string, threshold int) error {
//	ws.AlertsConfigs[productId] = ws.AlertConfigService.AddAlertConfig(ws.Id, productId, threshold)
//}
