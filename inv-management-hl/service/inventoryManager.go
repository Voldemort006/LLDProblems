package service

import (
	"fmt"
	"inv-management-hl/domain"
	"strconv"
	"sync"
)

type InventoryManager struct {
	Warehouses         map[string]*WarehouseService
	AlertConfigService *AlertConfigService
	mu                 sync.Mutex
}

func NewInventoryManager(alertConfigService *AlertConfigService) *InventoryManager {
	return &InventoryManager{
		Warehouses:         make(map[string]*WarehouseService),
		AlertConfigService: alertConfigService,
	}
}

func (im *InventoryManager) AddWarehouses() {
	for i := 1; i <= 100; i++ {
		ws := NewWarehouseService(strconv.Itoa(i), im.AlertConfigService)

		im.Warehouses[ws.Id] = ws
	}

	for k, ws := range im.Warehouses {
		fmt.Println("Added Warehouse " + k)
		fmt.Println(ws)
	}
}

//
//func (im *InventoryManager) AddInventory(warehouseId, productId string, qty int) error {}
//
//func (im *InventoryManager) RemoveInventory(warehouseId, productId string, qty int) error {}
//
//func (im *InventoryManager) TransferInventory(warehouseId, productId string, qty int) error {}

func (im *InventoryManager) AddAlertConfig(warehouseId, productId string, threshold int, listener domain.IReceiveAlert) error {
	im.mu.Lock()
	//im.mu.Lock()
	defer im.mu.Unlock()

	ws, exists := im.Warehouses[warehouseId]
	if !exists {
		return fmt.Errorf("warehouse not found")
	}

	alertConfig := im.AlertConfigService.AddAlertConfig(warehouseId, productId, threshold, listener)
	ws.AlertsConfigs[productId] = alertConfig

	return nil
}
