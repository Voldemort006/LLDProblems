package domain

type Warehouse struct {
	Id        int
	Location  string
	Inventory map[int]*Inventory
}
