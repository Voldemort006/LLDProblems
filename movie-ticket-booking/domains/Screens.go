package domains

type Screens struct {
	Id      int64
	Name    string
	Theatre *Theatres
	Seats   []*Seats
}
