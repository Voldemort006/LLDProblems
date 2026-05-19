package service

import "fmt"

type ConsoleAlert struct {
}

func NewConsoleAlert() *ConsoleAlert {
	return &ConsoleAlert{}
}

func (alert *ConsoleAlert) ReceiveAlert(message string) {
	fmt.Printf("Received Alert")
	fmt.Println(message)
}
