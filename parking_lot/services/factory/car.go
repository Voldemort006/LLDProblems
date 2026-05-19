package factory

type Car struct {
	VehicleType   string
	VehicleNumber string
	UserId        int64
}

const totalCarSlots = 1

//func init() {
//	// Automatically register Car when package is loaded
//	RegisterVehicle(&Car{})
//}

func (c *Car) TotalSlots() int64 {
	return totalCarSlots
}

func (c *Car) GetVehicleType() string {
	return "CAR"
}

func (c *Car) GetVehicleParkCost() float64 {
	return 2.0
}
