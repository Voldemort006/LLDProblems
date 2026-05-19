package main

import (
	"fmt"
	"inventoryManagement/domain"
	"inventoryManagement/service"
	"inventoryManagement/service/factory"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	warehouseService := service.NewWarehouseService()
	userService := service.NewUserService()
	skuService := service.NewSkuService()
	alertManagerService := service.NewAlertManagerService()
	lockingService := service.NewLockingService()

	inventoryManagementService := service.NewInventoryManagementService(
		warehouseService,
		skuService,
		userService,
		alertManagerService,
		lockingService,
	)

	_, user := inventoryManagementService.CreateUser(&domain.User{Id: 1, Name: "Sid", AlertChannel: []domain.IAlertChannel{
		factory.NewConsoleAlert(),
	}})

	sku := &domain.SKU{
		Id:           11,
		Threshold:    2,
		SubscribedBy: []*domain.User{user},
	}

	inv := &domain.Inventory{Id: 1, Quantity: 2, SKU: sku}

	w := &domain.Warehouse{
		Id:       1,
		Location: "some location",
		Inventory: map[int]*domain.Inventory{
			1: inv,
		},
	}

	inventoryManagementService.AddWarehouse(w)

	inventoryManagementService.AddInventoryToWarehouse(inv, w)

	fmt.Println(w.Inventory[1].Quantity)

	newInv := &domain.Inventory{Id: 1, Quantity: 1}

	inventoryManagementService.RemoveInventoryFromWarehouse(newInv, w)

	i := &domain.Inventory{Id: 10, Quantity: 1, SKU: sku}

	warehouse2 := &domain.Warehouse{Id: 11, Location: "some location", Inventory: map[int]*domain.Inventory{
		10: i,
	}}

	inventoryManagementService.AddWarehouse(warehouse2)

	//inventoryManagementService.TransferInventoryBetweenWarehouse(warehouse2, w, sku.Id, 1)

	fmt.Println("<M>", inventoryManagementService.CheckAvailabilityInWarehouse(sku.Id, 1)[1].Id)
}
