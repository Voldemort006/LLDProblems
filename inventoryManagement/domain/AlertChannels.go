package domain

type IAlertChannel interface {
	PushAlert(user *User, message string) error
	GetType() string
}
