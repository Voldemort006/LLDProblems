package domains

type MeetingTemporal struct {
	Id        int64
	CreatedAt int64
	Meeting   *Meeting
}
