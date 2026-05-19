package domain

type INotificationChannel interface {
	SendNotification()
	InsertNotification(notification *Notification)
}
