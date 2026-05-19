package domain

type NotificationScheduler struct {
	Id             string
	NotificationId string
	Notification   *Notification
	ScheduleAt     int64
	LastAttemptAt  int64
	NextAttemptAt  int64
	Status         string
	//(CREATED/IN_PROGRESS/SUCCESS/FAILED/DEAD)

	Retries        int
	Channel        IChannel
	Target         string
	IdempotencyKey string
}
