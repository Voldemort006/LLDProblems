Parking Lot
- What's the formula for calculating the fees(any surcharges)
- What will the types of vehicles
- Does parking lot have a lot of floors or one floor?
- Each car type has own parking slots?

Spot assignment, ticket management, fee calculation

Motorcycles, Cars, SUVs
Entry and exit by tickets
Reject entry when the parking lot is full
Throw error when someone has invalid ticket

Entities
    - Ticket
        - *Slot
        - entryTime
        - *Vehicle
        - userId
        - totalPrice
    - Vehicle
        - vehicleType
        - vehicleNumber
        - userId
    - User
        - userId
    - Slots
        - number
        - isAvailable
        - vehicleType
Service
    - ParkingService
        Takes the parking request
        Creates a ticket and parks the vehicle
        Unpark the vehicle
    - Ticket Service
        Create a ticket
        Calculates the price
    - Slot Service
        Finds a vacant spot
        Changes the status of a slot
    
Repo
    - SlotRepo
        map <int, *Slot>
        UpdateStatus
        GetSlot
        
    - TicketRepo
        map<int, *Ticket>
        InsertTicket
        MarkPaid
        GetTicket