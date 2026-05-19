package domain

type User struct {
	Id              int
	CoinsSubscribed []string // can make enum
	NotifChannels   []IChannel
}
