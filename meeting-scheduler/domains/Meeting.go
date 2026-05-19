package domains

type Meeting struct {
	Id          int64
	StartTime   int64
	Duration    int64
	UserId      int64
	MeetingRoom *MeetingRoom
}
