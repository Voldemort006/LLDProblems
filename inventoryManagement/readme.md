// ═══════════════════════════════════════════════════════════════════════════
// REQUIREMENTS
//
// Example (Tic Tac Toe):
//   1. Two players alternate placing X and O on a 3x3 grid.
//   2. A player wins by completing a row, column, or diagonal.
//   Out of Scope: UI, AI opponent, networking
// ═══════════════════════════════════════════════════════════════════════════

Design an inventory management system that tracks products across multiple warehouses.
The system needs to handle adding and removing inventory, transferring stock between locations,
and alerting when inventory runs low.

Requirements:
1. Track inventory for products across multiple warehouses
2. Add stock to a specific warehouse (receiving shipments)
3. Remove stock from a specific warehouse (fulfilling orders)
4. Check availability: given a product and quantity, return which warehouses can fulfill it
5. Transfer stock between warehouses
6. Low-stock alerts
7. Reject operations that would result in negative inventory
8. System must be thread-safe to handle concurrent operations
9. Throw appropriate errors like 400 when user tries to reduce inventory to negative value or some warehouse doesn't exist that is provided in payload


// ═══════════════════════════════════════════════════════════════════════════
// ENTITIES & RELATIONSHIPS
//
// Example (Tic Tac Toe):
//   Game, Board, Player
// ═══════════════════════════════════════════════════════════════════════════
1. Warehouse
2. User
3. SKU
4. AlertManager
5. AlertChannel(Email, SMS, Console) ->
6. InventoryManagementService


// ═══════════════════════════════════════════════════════════════════════════
// CLASS DESIGN
//
// Example (Tic Tac Toe):
//   class Game:
//     - board: Board
//     - currentPlayer: Player
//     + makeMove(row, col) -> bool
// ═══════════════════════════════════════════════════════════════════════════
Inventory
sku *SKU
quantity int

Warehouse
- id       string
- location string
- Inventory map<skuId, *Inventory>

SKU
- Id
- Threshold
- SubscribedBy []*User

SKUService
- map<skuId, *SKU>
- createSKU(s *SKU) -> err
- addUser(u *User, s *SKU) -> err

WarehouseService
- Warehouses []*Warehouse

    AddWareHouse(w *Warehouse) -> err, *Warehouse
    AddInventory(s *Inventory, w *Warehouse) -> err
    RemoveInventory(s *Inventory, w *Warehouse) -> err
    CheckInventory(skuId string, quantity int) -> []Warehouse

User
- id
- name
- AlertChannels []IAlertChannel

UserService
- users []*User

    addChannel(u *User, c *IAlertChannel) -> err
    removeChannel(u *User, c *IAlertChannel)

AlertManagerService
sendAlert(c []IAlertChannels, message) -> []err

IAlertChannel
pushAlert(message)

ConsoleAlertchannel
pushAlert(message)
type: EMAIL/SMS

InventoryManagementService
*WarehouseService
*AlertManager
*SKUService
*UserService
mu sync.mutex // for locking

    AddInventoryToWarehouse(s *SKU, w *Warehouse) -> err
    AddWarehouse(w *Warehouse) -> warehouse
    TransferInventoryBetweenWarehouse(receiver *Warehouse, sender *Warehouse, sku *sku)
    RemoveInventoryFromWarehouse(s *SKU, w *Warehouse) -> err, 202 if success
    CheckAvailabilityInWarehouse(skuId string, quantity int) -> err, 202 if success
    SendAlert(c []IAlertChannel)
    SubscribeToSKU(u *user, sku *Sku) -> err
    InsertSKU(s *sku) -> err
    AddChannel(u *User, c *IAlertChannel) -> err
    RemoveChannel(u *User, c *IAlertChannel) -> err


// ═══════════════════════════════════════════════════════════════════════════
// IMPLEMENTATION
// ═══════════════════════════════════════════════════════════════════════════

