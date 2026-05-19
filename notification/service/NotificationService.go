package service

import (
	"notification/domain"
	"sync"

	"github.com/google/uuid"
)

type NotificationService struct {
	Notifications map[string]*domain.Notification

	mu sync.Mutex
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		Notifications: make(map[string]*domain.Notification),
	}
}

func (ns *NotificationService) AddNotification(payload string, userId string, sendAt int64) *domain.Notification {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	id := uuid.NewString()

	notification := &domain.Notification{
		Payload: payload,
		UserId:  userId,
		SendAt:  sendAt,
		Id:      id,
	}

	ns.Notifications[id] = notification

	return ns.Notifications[id]
}
