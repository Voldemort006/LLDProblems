package service

import (
	"bitgo2026/domain"
	"math/rand"
)

type UserService struct {
	Users             map[int]*domain.User
	UsersByCoinsIndex map[string][]*domain.User
	//map[string]map[int]*User
}

func NewUserService() *UserService {
	return &UserService{
		UsersByCoinsIndex: make(map[string][]*domain.User),
		Users:             make(map[int]*domain.User),
	}
}

func (service *UserService) AddUser(coins []string, channels []domain.IChannel) *domain.User {
	user := &domain.User{
		Id:              rand.Int(),
		CoinsSubscribed: coins,
		NotifChannels:   channels,
	}

	service.Users[user.Id] = user

	for _, coin := range coins {
		if _, ok := service.UsersByCoinsIndex[coin]; !ok {
			service.UsersByCoinsIndex[coin] = make([]*domain.User, 0)
		}
		service.UsersByCoinsIndex[coin] = append(service.UsersByCoinsIndex[coin], user)
	}

	return user
}

func (service *UserService) AddChannel(userId int, ch domain.IChannel) *domain.User {
	// check if user exists or not
	user := service.Users[userId]

	user.NotifChannels = append(user.NotifChannels, ch)

	service.Users[userId] = user

	return user
}

func (service *UserService) SubscribeToCoin(userId int, coin string) *domain.User {
	user := service.Users[userId]

	user.CoinsSubscribed = append(user.CoinsSubscribed, coin)

	if _, ok := service.UsersByCoinsIndex[coin]; !ok {
		service.UsersByCoinsIndex[coin] = make([]*domain.User, 0)
	}
	service.UsersByCoinsIndex[coin] = append(service.UsersByCoinsIndex[coin], user)

	service.Users[userId] = user

	return user
}

func (service *UserService) UnsubscribeFromCoin(userId int, coin string) *domain.User {
	user := service.Users[userId]

	var newSubscriptions []string

	for _, c := range user.CoinsSubscribed {
		if c != coin {
			newSubscriptions = append(newSubscriptions, c)
		}
	}

	//service.UsersByCoinsIndex[coin] = append(service.UsersByCoinsIndex[coin], user)
	// we have to remove user when he unsubscribe from coin
	user.CoinsSubscribed = newSubscriptions

	service.Users[userId] = user

	return user
}

func (service *UserService) GetAllUsersForCoin(coin string) []*domain.User {
	return service.UsersByCoinsIndex[coin]
}
