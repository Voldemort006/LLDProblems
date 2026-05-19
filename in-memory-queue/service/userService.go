package service

import (
	"fmt"
	"in-memory-queue/apperror"
	"in-memory-queue/domain"
	"in-memory-queue/utils"
	"sync"

	"github.com/google/uuid"
)

type UserService struct {
	Users map[string]*domain.User
	mu    sync.RWMutex
}

func NewUserService() *UserService {
	return &UserService{
		Users: make(map[string]*domain.User),
	}
}

func (s *UserService) AddUser() *domain.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	newId := uuid.New().String()

	s.Users[newId] = &domain.User{
		Id:            newId,
		Notifications: make(map[string]*domain.Notification),
	}

	return s.Users[newId]
}

func (s *UserService) GetUser(id string) *domain.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.Users[id]
	if !ok {
		return nil
	}

	return user
}

func (s *UserService) ReceiveNotification(userId string, notification *domain.Notification, channel utils.NotificationChannel) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.Users[userId]
	if !ok {
		return apperror.NewNotFound("user %s doesn't exist in system", userId)
	}

	fmt.Printf("Notification %s with message %q received for userId %s on channel %s\n", notification.Id, notification.Payload, userId, channel)

	user.Notifications[notification.Id] = notification
	return nil
}
