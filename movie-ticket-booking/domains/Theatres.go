package domains

type Theatres struct {
	Id      int64
	Name    string
	City    string
	Shows   []*Shows
	Screens []*Screens
}
