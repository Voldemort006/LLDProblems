package domain

type Notification struct {
	Id      string
	Payload string
	Channel []INotificationChannel
	Users   []*User
}
