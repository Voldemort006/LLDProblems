package service

import (
	"fmt"
	"inventoryManagement/domain"
)

type WarehouseService struct {
	Warehouses map[int]*domain.Warehouse
}

func NewWarehouseService() *WarehouseService {
	return &WarehouseService{
		Warehouses: make(map[int]*domain.Warehouse),
	}
}

func (w *WarehouseService) AddWarehouse(warehouse *domain.Warehouse) (error, *domain.Warehouse) {
	if _, ok := w.Warehouses[warehouse.Id]; ok {
		return fmt.Errorf("warehouse with id %d already exists", warehouse.Id), nil
	}

	w.Warehouses[warehouse.Id] = warehouse

	return nil, w.Warehouses[warehouse.Id]
}

func (w *WarehouseService) AddInventory(s *domain.Inventory, warehouse *domain.Warehouse) error {
	if _, ok := w.Warehouses[warehouse.Id]; !ok {
		return fmt.Errorf("warehouse with id %d doesn't exists", warehouse.Id)
	}

	if _, ok := warehouse.Inventory[s.SKU.Id]; !ok {
		warehouse.Inventory[s.SKU.Id] = s
	} else {
		inventory := warehouse.Inventory[s.SKU.Id]
		inventory.Quantity += s.Quantity

		warehouse.Inventory[s.SKU.Id] = inventory
	}

	return nil
}

func (w *WarehouseService) RemoveInventory(s *domain.Inventory, warehouse *domain.Warehouse) (error, *domain.Inventory) {
	if _, ok := w.Warehouses[warehouse.Id]; !ok {
		return fmt.Errorf("warehouse with id %d doesn't exists", warehouse.Id), nil
	}

	if _, ok := warehouse.Inventory[s.Id]; !ok {
		return fmt.Errorf("inventory with id %d doesn't exists in warehouse with id: %d", s.Id, warehouse.Id), nil
	}

	if warehouse.Inventory[s.Id].Quantity < 0 {
		return fmt.Errorf("inventory with id %d has negative quantity: %d. Can not remove inventory", s.Id, warehouse.Inventory[s.Id].Quantity), nil
	}

	warehouse.Inventory[s.Id].Quantity -= s.Quantity

	return nil, warehouse.Inventory[s.Id]
}

func (w *WarehouseService) CheckInventory(skuId, quantity int) []*domain.Warehouse {
	res := make([]*domain.Warehouse, 0)

	for _, warehouse := range w.Warehouses {
		inv := w.WarehouseHasSku(warehouse.Inventory, skuId)

		if inv != nil && inv.Quantity >= quantity {
			res = append(res, warehouse)
		}
	}

	return res
}

func (w *WarehouseService) WarehouseHasSku(inventory map[int]*domain.Inventory, skuId int) *domain.Inventory {
	for _, inv := range inventory {
		if inv.SKU.Id == skuId {
			return inv
		}
	}

	return nil
}

func (w *WarehouseService) GetWarehouse(warehouse *domain.Warehouse) *domain.Warehouse {
	wh, ok := w.Warehouses[warehouse.Id]

	if !ok {
		return nil
	}

	return wh
}

func (w *WarehouseService) GetInventoryInWarehouse(inventory *domain.Inventory, warehouse *domain.Warehouse) *domain.Inventory {
	for _, inv := range warehouse.Inventory {
		if inv.Id == inventory.Id {
			return inv
		}
	}

	return nil
}
