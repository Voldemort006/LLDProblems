package service

import (
	"bitgo2026/domain"
	"math/rand"
	"sync"
)

type NotificationService struct {
	Notifications map[int]*domain.Notification
	mu sync.Mutex
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		Notifications: make(map[int]*domain.Notification),
	}
}

func (ns *NotificationService) AddNotification(message, coin string) *domain.Notification {
	notif := &domain.Notification{
		Message: message,
		Coin:    coin,
		Id:      rand.Int(),
	}

	ns.mu.Lock()
	defer ns.mu.Unlock()

	ns.Notifications[notif.Id] = notif

	return notif
}
