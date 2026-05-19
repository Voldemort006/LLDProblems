package domains

import "parking_lot/services/factory"

type Ticket struct {
	Id         int64
	Slot       *Slot
	EntryTime  int64
	Vehicle    factory.IVehicleFactory
	UserId     int64
	TotalPrice float64
	IsPaid     bool
}
