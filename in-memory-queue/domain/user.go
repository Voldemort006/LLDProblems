package domain

type User struct {
	Id            string
	Notifications map[string]*Notification
}
