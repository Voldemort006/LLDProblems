Design a parking lot system where different types of vehicles can park,
and the system manages spot assignment and calculates fees upon exit.

Requirements
1. What kinds of vehicles - MOTORCYCLE/CAR
2. What's the pricing system - it's flat-rate or tiered pricing/surge pricing. If tiered pricing, we can
have decorator design pattern - pricing is hourly rate
3. Do we have to handle concurrent entries of vehicles? Basically can we have multiple entry gates?
4. Do we have one parking lot or many parking lots?
5. When a vehicle enters, they get a ticket. They need to provide ticketId when they leave
6. Throw error when the lot is full or when they leave with invalid ticket
7. What if user misplaces their ticket? Do we need a search system 
8. No payment, cameras infra and user management
9. Simple spot management algorithm

Pricing is hourly rate

Core Entities
- Vehicle
    userId, id, vehicleType
- Spot
  - SpotType, id, floor
- ParkingLot
  - []Spots
- Ticket
  - id
  - userId
  - startTime
  - endTime
  - spotId
  - vehicleId
  - totalPrice
  - status : CREATED/PAID
IVehicle
  - GetVehicleType
  - GetVehicleId

Classes
- VehicleService
  - map[string]*Ivehicle
  - AddVehicle(userId, vehicleType string)
  
- TicketService
  - map[string]*Ticket
  - AddTicket(userId)
  - GetTotalPrice(ticketId string)
  - UpdateEndTime(ticketId string)

- SpotService
  - map[string]*Spot
  - map[string]int occupiedspotIds
  
    AssignSpotsInConstructor
    UpdateStatusOfSpot(spotId string)
    FindAvailableSpots(vehicleType string) *Spot
ParkingLotService
    spotService *SpotService
    ticketService *TicketService
    ParkVehicle(userId string, vehicleType string)
    ExitVehicle()
    ComputeFees()
    
    