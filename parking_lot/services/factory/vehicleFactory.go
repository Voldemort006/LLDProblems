package factory

import "fmt"

type IVehicleFactory interface {
	TotalSlots() int64
	GetVehicleType() string
	GetVehicleParkCost() float64
}

//// Global registry to store all vehicle types
//var vehicleRegistry = make([]IVehicleFactory, 0)
//
//// RegisterVehicle adds a vehicle type to the registry
//func RegisterVehicle(vehicle IVehicleFactory) {
//	vehicleRegistry = append(vehicleRegistry, vehicle)
//}
//
//// GetAllVehicles returns all registered vehicle types
//func GetAllVehicles() []IVehicleFactory {
//	return vehicleRegistry
//}

type VehicleFactory struct {
}

func (v *VehicleFactory) GetVehicleObject(vehicleType, vehicleNumber string, userId int64) (IVehicleFactory, error) {
	switch vehicleType {
	case "Car":
		return &Car{
			VehicleType:   vehicleType,
			VehicleNumber: vehicleNumber,
			UserId:        userId,
		}, nil
	case "MotorCycle":
		return &MotorCycle{
			VehicleType:   vehicleType,
			VehicleNumber: vehicleNumber,
			UserId:        userId,
		}, nil
	}

	return nil, fmt.Errorf("vehicleFactory.GetVehicleObject() unknown VehicleType: %s", vehicleType)
}
