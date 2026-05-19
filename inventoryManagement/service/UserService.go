package service

import (
	"fmt"
	"inventoryManagement/domain"
)

type UserService struct {
	Users map[int]*domain.User
}

func NewUserService() *UserService {
	return &UserService{
		Users: map[int]*domain.User{},
	}
}

func (s *UserService) AddChannel(user *domain.User, c domain.IAlertChannel) error {
	if _, ok := s.Users[user.Id]; !ok {
		return fmt.Errorf("user with id: %+v does not exists", user.Id)
	}

	user.AlertChannel = append(user.AlertChannel, c)

	return nil
}

func (s *UserService) RemoveChannel(user *domain.User, c domain.IAlertChannel) error {
	if _, ok := s.Users[user.Id]; !ok {
		return fmt.Errorf("user with id: %+v does not exists", user.Id)
	}

	for i := 0; i < len(user.AlertChannel); i++ {
		if user.AlertChannel[i] == c {
			user.AlertChannel[i] = user.AlertChannel[len(user.AlertChannel)-1]
			break
		}
	}

	user.AlertChannel = user.AlertChannel[:len(user.AlertChannel)-1]

	return nil
}

func (s *UserService) CreateUser(u *domain.User) (error, *domain.User) {
	if _, ok := s.Users[u.Id]; ok {
		return fmt.Errorf("user with id: %+v already exists", u.Id), nil
	}

	s.Users[u.Id] = u

	return nil, u
}
