package domains

type Shows struct {
	Id         int64
	Movie      *Movies
	From       string
	To         string
	Screen     *Screens
	SeatStatus map[*Seats]string
}
