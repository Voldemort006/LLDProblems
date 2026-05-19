package utils

type NotificationChannel string

const (
	EMAIL      NotificationChannel = "EMAIL"
	CONSOLELOG NotificationChannel = "ConsoleLog"
)

var NotificationChannels = []NotificationChannel{
	EMAIL,
	CONSOLELOG,
}
