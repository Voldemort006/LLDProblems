package service

import (
	"in-memory-queue/apperror"
	"in-memory-queue/domain"
	"in-memory-queue/utils"
	"sync"
)

type NotificationOrchestrator struct {
	UserService          *UserService
	NotificationService  *NotificationService
	NotificationChannels map[utils.NotificationChannel]domain.INotificationChannel
}

var once sync.Once

var notificationOrchestrator *NotificationOrchestrator

func NewNotificationOrchestrator(userService *UserService, NotificationService *NotificationService) *NotificationOrchestrator {
	once.Do(func() {
		notifChannels := make(map[utils.NotificationChannel]domain.INotificationChannel)

		for _, channel := range utils.NotificationChannels {
			notifChannels[channel] = getChannel(channel, userService)
		}

		notificationOrchestrator = &NotificationOrchestrator{
			UserService:          userService,
			NotificationService:  NotificationService,
			NotificationChannels: notifChannels,
		}
	})

	return notificationOrchestrator
}

func (no *NotificationOrchestrator) AddUser() *domain.User {
	return no.UserService.AddUser()
}

func (no *NotificationOrchestrator) AddNotification(payload string, channels []utils.NotificationChannel, users []*domain.User) (*domain.Notification, error) {
	if err := no.validateAddNotificationPayload(payload, users); err != nil {
		return nil, err
	}

	var notifChannels []domain.INotificationChannel
	for _, channel := range channels {
		registeredChannel := no.NotificationChannels[channel]
		if registeredChannel == nil {
			return nil, apperror.NewBadRequest("channel %s not found", channel)
		}
		notifChannels = append(notifChannels, registeredChannel)
	}

	notification := no.NotificationService.AddNotification(payload, notifChannels, users)

	for _, registeredChannel := range notifChannels {
		registeredChannel.InsertNotification(notification)
	}

	return notification, nil
}

func (no *NotificationOrchestrator) validateAddNotificationPayload(payload string, users []*domain.User) error {
	if len(payload) == 0 || len(payload) > 100 {
		return apperror.NewBadRequest("payload length must be between 1 and 100, got %d", len(payload))
	}

	for _, user := range users {
		if no.UserService.GetUser(user.Id) == nil {
			return apperror.NewNotFound("user %s does not exist", user.Id)
		}
	}

	return nil
}

func getChannel(notificationChannel utils.NotificationChannel, userService *UserService) domain.INotificationChannel {
	switch notificationChannel {
	case utils.EMAIL:
		return NewEmailChannel(userService)
	case utils.CONSOLELOG:
		return NewLogChannel(userService)
	default:
		return nil
	}
}
