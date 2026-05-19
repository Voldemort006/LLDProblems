package Services

import (
	"fmt"
	"math/rand"
	"meeting-scheduler/domains"
	"sync"
	"time"
)

type MeetingTemporalService struct {
	MeetingTemporal map[int64]*domains.MeetingTemporal
	mu              sync.Mutex
	ch              chan *domains.MeetingTemporal
}

func NewMeetingTemporalService() *MeetingTemporalService {
	mt := &MeetingTemporalService{
		MeetingTemporal: make(map[int64]*domains.MeetingTemporal),
		ch:              make(chan *domains.MeetingTemporal, 1000),
	}

	mt.DeleteTombstones()

	return mt
}

func (mt *MeetingTemporalService) AddMeetingTemporal(meeting *domains.MeetingTemporal) *domains.MeetingTemporal {
	mt.mu.Lock()
	defer mt.mu.Unlock()

	meeting.Id = rand.Int63()

	mt.MeetingTemporal[meeting.Id] = meeting

	mt.ch <- meeting

	return meeting
}

func (mt *MeetingTemporalService) DeleteTombstones() {
	go func() {
		for meetingTemporal := range mt.ch {
			go func() {
				time.Sleep(10 * time.Second)
				mt.mu.Lock()

				fmt.Printf("deleting from meetingTemporal temporal: %v\n", meetingTemporal.Meeting.Id)

				delete(mt.MeetingTemporal, meetingTemporal.Id)

				mt.mu.Unlock()
			}()
		}
	}()
}
