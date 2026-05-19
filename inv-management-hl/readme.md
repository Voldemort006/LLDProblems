Design an inventory management system that tracks products across multiple warehouses.
The system needs to handle adding and removing inventory, 
transferring stock between locations, and alerting when inventory runs low.

Questions
1. Fixed set of warehouses. No dynamic addition of warehouses
2. How the alerts will be set up? -> alerts will be per product per warehouse. Alert will fire when
inventory goes below threshold
3. alert firing should call an interface. delivery is not our problem
4. Stock can't go below 0 in any warehouse for any product
5. Handle concurrency when two process are trying to access the same inventory in the same warehouse
6. Product catalog, order management and payments is out of scope

Final Requirements
1. Add/remove inventory of a product
2. Fire alert when inventory goes below threshold
3. transfer inventory of a product between multiple warehouses -> check for deadlock
4. Reject operations that would lead to negative inventory

Core Entities
1. Product -> productId as string, stock as int
2. Warehouse
3. AlertConfigs
4. IReceiveAlertMessage -> send alert message to different channels
5. InventoryManager

Class Design
1. Warehouse
    productsInventory map[string]int
    alertConfigs []AlertConfigs
    Id string
   - AddInventory(productId string, stock int)
   - DeleteInventory(productId string, stock int)
   - AddAlertConfig(productId, warehouseId, threshold)
2. AlertConfigs
    - id string
    - warehouseId string
    - productId string
    - threshold int
3. IReceiveAlert -> printAlert(message string)
4. ConsoleAlert -> printAlert(message string) -> prints on console
5. AlertManager
   object to ConsoleAlert
6. InventoryManager
   warehouses map[int]*Warehouse
    AddInventory()
    DeleteInventory()
    TransferInventory()
   