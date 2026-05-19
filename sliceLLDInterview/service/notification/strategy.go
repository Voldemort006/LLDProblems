package notification

// Notification is the channel-agnostic payload that every Strategy knows how
// to deliver. New delivery channels (email, SMS, push, etc.) can be added by
// implementing Strategy without touching callers.
type Notification struct {
	RecipientUserID string
	Subject         string
	Body            string
}

// Strategy abstracts the "how" of sending a notification. Implementations are
// responsible only for delivery; deciding whether a notification should be
// sent lives in Service.
type Strategy interface {
	SendNotification(notification Notification) error
}
