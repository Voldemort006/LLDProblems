package domain

type AlertConfig struct {
	WarehouseId string
	ProductId   string
	Threshold   int
	Id          string
	Listener    IReceiveAlert
}
