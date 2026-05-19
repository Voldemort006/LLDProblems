package service

import (
	"fmt"
	"in-memory-queue/domain"
	"in-memory-queue/utils"
)

type EmailChannel struct {
	ch          chan *domain.Notification
	noOfWorkers int
	UserService *UserService
}

func NewEmailChannel(userService *UserService) *EmailChannel {
	newEmailChannel := &EmailChannel{
		ch:          make(chan *domain.Notification, 1000),
		UserService: userService,
		noOfWorkers: 5,
	}

	go newEmailChannel.SendNotification()

	return newEmailChannel
}

func (ec *EmailChannel) InsertNotification(notification *domain.Notification) {
	ec.ch <- notification
}

func (ec *EmailChannel) SendNotification() {
	for worker := 0; worker < ec.noOfWorkers; worker++ {
		go func(worker int) {
			for notif := range ec.ch {
				for _, user := range notif.Users {
					fmt.Printf("sending email to userId:%+v and notificationId: %+v\n on worker: %+v\n", user.Id, notif.Id, worker)

					err := ec.UserService.ReceiveNotification(user.Id, notif, utils.EMAIL)

					if err != nil {
						fmt.Printf("error: %+v in sending notificationId:%+v to userId: %+v\n", err, notif.Id, user.Id)
					}
				}
			}
		}(worker)
	}
}
