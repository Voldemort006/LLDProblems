package Services

import (
	"math/rand"
	"meeting-scheduler/domains"
)

type MeetingService struct {
	Meetings map[int64]*domains.Meeting
}

func NewMeetingService() *MeetingService {
	return &MeetingService{
		Meetings: make(map[int64]*domains.Meeting),
	}
}

func (ms *MeetingService) AddMeeting(meeting *domains.Meeting) *domains.Meeting {
	meeting.Id = rand.Int63()

	ms.Meetings[meeting.Id] = meeting

	return meeting
}
