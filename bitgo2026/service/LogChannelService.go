package service

import "fmt"

type LogChannelService struct {
}

func NewLogChannelService() *LogChannelService {
	return &LogChannelService{}
}

func (lcs *LogChannelService) PushNotification(message string, userId int) {
	fmt.Printf("Sending notification to user: %+v\n", userId)
	fmt.Printf("Log Channel Push Notification Message: %s\n", message)
}
