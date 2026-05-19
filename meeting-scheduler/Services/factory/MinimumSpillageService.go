package factory

import (
	"meeting-scheduler/Services/Helper"
	"meeting-scheduler/domains"
	"sort"
)

type MinimumSpillageService struct {
}

func (mss *MinimumSpillageService) FindVacantRoom(meetingRooms map[int64]*domains.MeetingRoom, meetings map[int64]*domains.Meeting, startTime string, duration int64) *domains.MeetingRoom {
	meetingsGroupedByMeetingRoom := make(map[int64][]*domains.Meeting)

	interval := Helper.GetInterval(startTime, duration)

	maxSpillage := int64(1e10)

	var vacantMeetingRoom *domains.MeetingRoom

	for _, meeting := range meetings {
		meetingsGroupedByMeetingRoom[meeting.MeetingRoom.Id] = append(meetingsGroupedByMeetingRoom[meeting.MeetingRoom.Id], meeting)
	}

	for _, meetingRoom := range meetingRooms {
		sort.Slice(meetingsGroupedByMeetingRoom[meetingRoom.Id], func(i, j int) bool {
			return meetingsGroupedByMeetingRoom[meetingRoom.Id][i].StartTime < meetingsGroupedByMeetingRoom[meetingRoom.Id][j].StartTime
		})

		allMeetings := meetingsGroupedByMeetingRoom[meetingRoom.Id]

		if len(allMeetings) == 0 {
			return meetingRoom
		}

		doesIntersect := false

		for _, meeting := range allMeetings {
			if Helper.CheckIntersection(interval, []int64{meeting.StartTime, meeting.StartTime + meeting.Duration}) {
				doesIntersect = true
				break
			}
		}

		if !doesIntersect {
			totalSpillage := int64(0)
			for i, meeting := range allMeetings {
				if meeting.StartTime < interval[0] {
					continue
				}

				if i != 0 {
					totalSpillage = meeting.StartTime + allMeetings[i-1].StartTime + allMeetings[i-1].Duration - duration
				} else {
					totalSpillage = meeting.StartTime - duration
				}

				break
			}

			if totalSpillage < maxSpillage {
				maxSpillage = totalSpillage
				vacantMeetingRoom = meetingRoom
			}
		}
	}

	if maxSpillage == 1e10 {
		return nil
	}

	return vacantMeetingRoom
}
