package factory

import (
	"fmt"
	"inventoryManagement/domain"
)

type ConsoleAlert struct {
	Type string
}

func NewConsoleAlert() *ConsoleAlert {
	return &ConsoleAlert{
		Type: "ConsoleAlert",
	}
}

func (c *ConsoleAlert) GetType() string {
	return c.Type
}

func (c *ConsoleAlert) PushAlert(user *domain.User, message string) error {
	fmt.Printf("Alert received for user: %d. Message %s \n", user.Id, message)
	return nil
}
