package factory

type MotorCycle struct {
	VehicleType   string
	VehicleNumber string
	UserId        int64
}

const totalMotorCycleSlots = 10

//func init() {
//	// Automatically register MotorCycle when package is loaded
//	RegisterVehicle(&MotorCycle{})
//}

func (m *MotorCycle) TotalSlots() int64 {
	return totalMotorCycleSlots
}

func (m *MotorCycle) GetVehicleType() string {
	return "MOTORCYLE"
}

func (m *MotorCycle) GetVehicleParkCost() float64 {
	return 1.0
}
