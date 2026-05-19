package domain

import "notification/utils"

type IChannel interface {
	SendNotification(notification *Notification) error
	Type() utils.ChannelConst
}
