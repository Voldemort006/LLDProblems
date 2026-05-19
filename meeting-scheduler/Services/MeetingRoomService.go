package Services

import (
	"fmt"
	"meeting-scheduler/domains"
)

type MeetingRoomService struct {
	MeetingRoom map[int64]*domains.MeetingRoom
}

func NewMeetingRoomService(totalMeetingRooms int64) *MeetingRoomService {
	meetingRooms := make(map[int64]*domains.MeetingRoom, totalMeetingRooms)

	for i := 0; i < int(totalMeetingRooms); i++ {
		newMeetingRoom := &domains.MeetingRoom{
			Id:       int64(i),
			Capacity: i + 1,
			Name:     fmt.Sprintf("%d", i),
		}

		meetingRooms[newMeetingRoom.Id] = newMeetingRoom
	}

	return &MeetingRoomService{
		MeetingRoom: meetingRooms,
	}
}
