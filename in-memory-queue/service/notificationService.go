package service

import (
	"in-memory-queue/domain"
	"sync"

	"github.com/google/uuid"
)

type NotificationService struct {
	mu            sync.Mutex
	Notifications map[string]*domain.Notification
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		Notifications: make(map[string]*domain.Notification),
	}
}

func (ns *NotificationService) AddNotification(payload string, channels []domain.INotificationChannel, users []*domain.User) *domain.Notification {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	newId := uuid.New().String()

	ns.Notifications[newId] = &domain.Notification{
		Id:      newId,
		Payload: payload,
		Channel: channels,
		Users:   users,
	}

	return ns.Notifications[newId]
}
