package domains

type Slot struct {
	Id          int64
	IsAvailable bool
	VehicleType string
	Floor       int64
}
