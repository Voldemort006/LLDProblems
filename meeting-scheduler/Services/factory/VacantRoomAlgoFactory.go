package factory

import "meeting-scheduler/domains"

type IVacantRoomAlgo interface {
	FindVacantRoom(meetingRooms map[int64]*domains.MeetingRoom, meetings map[int64]*domains.Meeting, startTime string, duration int64) *domains.MeetingRoom
}

func NewVacantRoomAlgoFactory(algoType int64) IVacantRoomAlgo {
	switch algoType {
	case 1:
		return &MinimumSpillageService{}
	}

	panic("invalid algo type")
}
