package notification

import "log"

// PrintToLogService is a Strategy that writes the notification to the
// application log. Useful for local development and as a fallback sink until
// real delivery channels are wired in.
type PrintToLogService struct{}

func NewPrintToLogService() *PrintToLogService {
	return &PrintToLogService{}
}

func (printToLogService *PrintToLogService) SendNotification(notification Notification) error {
	log.Printf("[NOTIFICATION] recipientUserID=%s subject=%q body=%q",
		notification.RecipientUserID, notification.Subject, notification.Body)
	return nil
}
