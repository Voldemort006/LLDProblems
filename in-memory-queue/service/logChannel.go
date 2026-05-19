package service

import (
	"fmt"
	"in-memory-queue/domain"
	"in-memory-queue/utils"
)

type LogChannel struct {
	ch          chan *domain.Notification
	UserService *UserService
}

func NewLogChannel(userService *UserService) *LogChannel {
	newLogChannel := &LogChannel{
		ch:          make(chan *domain.Notification, 1000),
		UserService: userService,
	}

	go newLogChannel.SendNotification()

	return newLogChannel
}

func (lc *LogChannel) InsertNotification(notification *domain.Notification) {
	// reject messages if the queue is full
	lc.ch <- notification
}

func (lc *LogChannel) SendNotification() {
	for notif := range lc.ch {
		for _, user := range notif.Users {
			fmt.Printf("sending log to userId:%+v and notificationId: %+v\n", user.Id, notif.Id)

			err := lc.UserService.ReceiveNotification(user.Id, notif, utils.CONSOLELOG)

			if err != nil {
				fmt.Printf("error: %+v in sending notificationId:%+v to userId: %+v\n", err, notif.Id, user.Id)
			}
		}
	}
}
