package service

import "bitgo2026/domain"

type NotificationManager struct {
	NotificationService *NotificationService
	UserService         *UserService
}

func NewNotificationManager(n *NotificationService, u *UserService) *NotificationManager {
	return &NotificationManager{
		NotificationService: n,
		UserService:         u,
	}
}

func (n *NotificationManager) AddNotification(message string, coin string) *domain.Notification {
	// do the validation and throw error if vaidation fails
	return n.NotificationService.AddNotification(message, coin)
}

func (n *NotificationManager) AddUser(coins []string, channels []domain.IChannel) *domain.User {
	return n.UserService.AddUser(coins, channels)
}

// unsubcribe/subsribe

func (n *NotificationManager) PushNotification(notification *domain.Notification) {
	users := n.UserService.GetAllUsersForCoin(notification.Coin)

	for _, user := range users {
		for _, ch := range user.NotifChannels {
			ch.PushNotification(notification.Message, user.Id)
		}
	}
}

// will be at level of channel and notification
//
//id
//1_1_userId  status()
//
//n1_c1_user1
//c1
//user1
