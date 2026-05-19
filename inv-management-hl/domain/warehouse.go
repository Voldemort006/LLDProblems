package domain

type Warehouse struct {
	Id                string
	ProductsInventory map[string]int
	AlertsConfigs     []*AlertConfig
}
