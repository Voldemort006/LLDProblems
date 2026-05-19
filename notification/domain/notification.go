package domain

type Notification struct {
	Id      string
	Payload string
	UserId  string
	SendAt  int64
}
