package channels

import (
	"fmt"
	"notification/domain"
	"notification/utils"
)

type LogChannel struct {
}

func NewLogChannel() *LogChannel {
	return &LogChannel{}
}

func (lc *LogChannel) SendNotification(notification *domain.Notification) error {
	fmt.Printf("sending notification with notification id: %+v", notification)
	return nil
}

func (lc *LogChannel) Type() utils.ChannelConst {
	return utils.LogChannel
}
