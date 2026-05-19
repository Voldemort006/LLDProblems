package service

import (
	"fmt"
	"inventoryManagement/domain"
	"inventoryManagement/utils"
	"strconv"
	"sync"
)

type InventoryManagementService struct {
	WarehouseService    *WarehouseService
	SkuService          *SkuService
	UserService         *UserService
	AlertManagerService *AlertManagerService
	LockingService      *LockingService
	mu                  sync.RWMutex
}

func NewInventoryManagementService(w *WarehouseService, s *SkuService, u *UserService, a *AlertManagerService, l *LockingService) *InventoryManagementService {
	return &InventoryManagementService{
		WarehouseService:    w,
		SkuService:          s,
		UserService:         u,
		AlertManagerService: a,
		LockingService:      l,
	}
}

func (i *InventoryManagementService) AddInventoryToWarehouse(inv *domain.Inventory, w *domain.Warehouse) error {
	e := i.LockingService.AcquireLock(strconv.Itoa(inv.SKU.Id) + "_" + strconv.Itoa(w.Id))
	if e != nil {
		return e
	}
	defer i.LockingService.ReleaseLock(strconv.Itoa(inv.SKU.Id))

	err := i.WarehouseService.AddInventory(inv, w)

	if err != nil {
		fmt.Println(err)
	}

	return err
}

func (i *InventoryManagementService) RemoveInventoryFromWarehouse(inv *domain.Inventory, w *domain.Warehouse) (error, string) {
	i.LockingService.AcquireLock(strconv.Itoa(inv.SKU.Id) + "_" + strconv.Itoa(w.Id))

	inventoryBefore := i.WarehouseService.GetInventoryInWarehouse(inv, w)

	if inventoryBefore == nil {
		i.LockingService.ReleaseLock(strconv.Itoa(inv.SKU.Id) + "_" + strconv.Itoa(w.Id))

		return fmt.Errorf("inventory Not Found"), ""
	}

	err, updatedInv := i.WarehouseService.RemoveInventory(inv, w)
	i.LockingService.ReleaseLock(strconv.Itoa(inv.SKU.Id) + "_" + strconv.Itoa(w.Id))

	if err != nil {

		fmt.Println(err)

		return err, ""
	}

	qty := 0

	if updatedInv != nil {
		qty = updatedInv.Quantity
	}

	alertMsg := ""

	// instead of using defer, what we can do is unlock whenever we encounter an error or we reach here.
	// we don't need to keep the lock to send the alert
	if inventoryBefore.Quantity >= inventoryBefore.SKU.Threshold && (qty == 0 || updatedInv.Quantity < updatedInv.SKU.Threshold) {
		// this is fire and forget
		alertMsg = fmt.Sprintf("inventory %d removed from Warehouse %d and fired an alert\n", inv.Id, w.Id)
		//i.SendAlert(inv, w)
	}

	return err, alertMsg
}

func (i *InventoryManagementService) AddWarehouse(w *domain.Warehouse) (error, *domain.Warehouse) {
	i.mu.Lock()
	defer i.mu.Unlock()

	err, warehouse := i.WarehouseService.AddWarehouse(w)

	if err != nil {
		fmt.Println(err)
	}

	return err, warehouse

}

func (i *InventoryManagementService) TransferInventoryBetweenWarehouse(
	sender *domain.Warehouse,
	receiver *domain.Warehouse,
	skuId, quantity int) error {
	// check if warehouse has sku or not with required quantity
	// if not throw error, else deduct sku from sender and send sku to receiver

	if i.WarehouseService.GetWarehouse(receiver) == nil || i.WarehouseService.GetWarehouse(sender) == nil {
		return fmt.Errorf("either sender or receiver is nil")
	}

	lockKey := utils.GetTransferInventoryLock(sender.Id, receiver.Id)

	e := i.LockingService.AcquireLock(utils.GetTransferInventoryLock(sender.Id, receiver.Id))
	if e != nil {
		fmt.Println("Error acquiring lock:", e)
		return e
	}
	defer i.LockingService.ReleaseLock(lockKey)

	inv := i.WarehouseService.WarehouseHasSku(sender.Inventory, skuId)

	if inv == nil || inv.Quantity < quantity {
		return fmt.Errorf("sender warehouse inventory does not have quantity %d", quantity)
	}

	err, updatedInv := i.WarehouseService.RemoveInventory(&domain.Inventory{
		Quantity: quantity,
		Id:       inv.Id,
	}, sender)

	if err != nil {
		fmt.Println(err)
		return err
	}

	err = i.WarehouseService.AddInventory(&domain.Inventory{
		Quantity: quantity,
		Id:       inv.Id,
	}, receiver)

	if err != nil {
		fmt.Println(err)

		// add back inventory to sender
		i.WarehouseService.AddInventory(&domain.Inventory{
			Quantity: quantity,
			Id:       inv.Id,
		}, sender)

		return err
	}

	//inventory := i.WarehouseService.GetInventoryInWarehouse(inv, sender)

	if updatedInv == nil {
		return fmt.Errorf("inventory %d removed from Warehouse %d", inv.Id, receiver.Id)
	}

	if updatedInv.Quantity < updatedInv.SKU.Threshold {
		i.SendAlert(updatedInv, sender)
	}

	return nil
}

func (i *InventoryManagementService) CheckAvailabilityInWarehouse(skuId, quantity int) []*domain.Warehouse {
	return i.WarehouseService.CheckInventory(skuId, quantity)
}

func (i *InventoryManagementService) CreateUser(u *domain.User) (error, *domain.User) {
	err, user := i.UserService.CreateUser(u)

	if err != nil {
		fmt.Println(err)
		return err, nil
	}

	return nil, user
}

func (i *InventoryManagementService) SubscribeToSku(sku *domain.SKU, u *domain.User) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	err := i.SkuService.AddUserSubscription(u, sku)

	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (i *InventoryManagementService) InsertSKU(sku *domain.SKU) error {
	err := i.SkuService.CreateSku(sku)

	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (i *InventoryManagementService) AddAlertChannel(u *domain.User, c domain.IAlertChannel) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	err := i.UserService.AddChannel(u, c)

	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (i *InventoryManagementService) RemoveAlertChannel(u *domain.User, c domain.IAlertChannel) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	err := i.UserService.RemoveChannel(u, c)

	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (i *InventoryManagementService) SendAlert(inv *domain.Inventory, w *domain.Warehouse) []error {
	return i.AlertManagerService.SendAlerts(inv.SKU.SubscribedBy,
		fmt.Sprintf("Inventory id: %d has below threshold: %d quantities available in warehouse: %d. Available Quantity: %d for SKU: %d", inv.Id, inv.SKU.Threshold, w.Id, inv.Quantity, inv.SKU.Id))
}
