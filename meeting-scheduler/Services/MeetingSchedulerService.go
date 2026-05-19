package Services

import (
	"fmt"
	"meeting-scheduler/Services/Helper"
	"meeting-scheduler/Services/factory"
	"meeting-scheduler/domains"
	"time"
)

type MeetingScheduler struct {
	MinimumSpillageService factory.IVacantRoomAlgo
	MeetingService         *MeetingService
	MeetingRoomService     *MeetingRoomService
	MeetingTemporalService *MeetingTemporalService
}

func NewMeetingSchedulerService(totalMeetingRooms int64, algoType int64) *MeetingScheduler {
	return &MeetingScheduler{
		MinimumSpillageService: factory.NewVacantRoomAlgoFactory(algoType),
		MeetingService:         NewMeetingService(),
		MeetingRoomService:     NewMeetingRoomService(totalMeetingRooms),
		MeetingTemporalService: NewMeetingTemporalService(),
	}
}

func (ms *MeetingScheduler) ScheduleMeeting(userId int64, startTime string, duration int64) *domains.Meeting {
	vacantRoom := ms.MinimumSpillageService.FindVacantRoom(ms.MeetingRoomService.MeetingRoom, ms.MeetingService.Meetings, startTime, duration)

	if vacantRoom == nil {
		return nil
	}

	meeting := ms.MeetingService.AddMeeting(&domains.Meeting{
		Id:          -1,
		StartTime:   Helper.ConvertStartTimeToMinutes(startTime),
		Duration:    duration,
		UserId:      userId,
		MeetingRoom: vacantRoom,
	})

	ms.MeetingTemporalService.AddMeetingTemporal(&domains.MeetingTemporal{
		Meeting:   meeting,
		Id:        -1,
		CreatedAt: time.Now().UnixMilli(),
	})

	return meeting
}

func (ms *MeetingScheduler) PrintMeetingRoomTemporal() {
	now := time.Now().UnixMilli()

	for _, t := range ms.MeetingTemporalService.MeetingTemporal {
		if now-t.CreatedAt < 10000 {
			fmt.Printf("Meeting Id: %+v && Meeting Temporal: %+v\n", t.Meeting.Id, t.Meeting)
		}
	}
}
