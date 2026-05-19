package service

import (
	"fmt"
	"inventoryManagement/domain"
)

type AlertManagerService struct {
}

func NewAlertManagerService() *AlertManagerService {
	return &AlertManagerService{}
}

func (a *AlertManagerService) SendAlerts(users []*domain.User, message string) []error {
	allErrors := make([]error, 0)

	for _, user := range users {
		for _, ch := range user.AlertChannel {
			err := ch.PushAlert(user, message)
			if err != nil {
				fmt.Println(err)
				allErrors = append(allErrors, err)
			}
		}
	}

	return allErrors
}
