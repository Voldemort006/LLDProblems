package domain

type IChannel interface {
	PushNotification(message string, userId int)
}
