package domains

type Bookings struct {
	Id        int64
	Seats     []*Seats
	UserId    string
	TotalCost float64
	Status    string
	Theatre   *Theatres
	Show      *Shows
}
