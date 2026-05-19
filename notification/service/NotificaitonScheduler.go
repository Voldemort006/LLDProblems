package service

import (
	"fmt"
	"math"
	"notification/domain"
	"notification/service/channels"
	"notification/utils"
	"sync"
	"time"

	"github.com/google/uuid"
)

type NotificationScheduler struct {
	NotificationSchedules map[string]*domain.NotificationScheduler
	mu                    sync.RWMutex
	ch                    chan *domain.NotificationScheduler
	totalThreads          int
	maxRetries            int
}

func NewNotificationScheduler() *NotificationScheduler {
	return &NotificationScheduler{
		NotificationSchedules: make(map[string]*domain.NotificationScheduler),
		ch:                    make(chan *domain.NotificationScheduler, 1000),
		totalThreads:          4,
		maxRetries:            3,
	}
}

func (s *NotificationScheduler) AddNotificationSchedule(notification *domain.Notification) *domain.NotificationScheduler {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.NewString()

	channel := GetChannelFactory(utils.LogChannel)

	notificationSchedule := &domain.NotificationScheduler{
		Id:             id,
		NotificationId: notification.Id,
		Notification:   notification,
		ScheduleAt:     notification.SendAt,
		Status:         "CREATED",
		Retries:        0,
		Channel:        channel,
		IdempotencyKey: notification.Id + "_" + string(channel.Type()),
		NextAttemptAt:  notification.SendAt,
	}

	s.NotificationSchedules[id] = notificationSchedule

	return s.NotificationSchedules[id]
}

func (s *NotificationScheduler) SendNotifications() {
	for thread := 1; thread <= s.totalThreads; thread++ {
		go func() {
			for notificationSchedule := range s.ch {
				s.mu.RLock()
				if notificationSchedule.Retries >= s.maxRetries ||
					notificationSchedule.Status == "DEAD" ||
					notificationSchedule.Status == "SUCCESS" {
					s.mu.RUnlock()
					continue
				}

				if notificationSchedule.ScheduleAt > time.Now().Unix() || notificationSchedule.NextAttemptAt > time.Now().Unix() {
					go func(ns *domain.NotificationScheduler) {
						time.Sleep(time.Until(time.Unix(int64(math.Max(float64(ns.ScheduleAt), float64(ns.NextAttemptAt))), 0)))
						s.ch <- ns
					}(notificationSchedule)
					s.mu.RUnlock()
					continue
				}

				s.notify(notificationSchedule)
			}
		}()
	}
}

func (s *NotificationScheduler) notify(notificationSchedule *domain.NotificationScheduler) {
	s.mu.Lock()

	notificationSchedule.Status = "IN_PROGRESS"
	s.mu.Unlock()
	if err := notificationSchedule.Channel.SendNotification(notificationSchedule.Notification); err != nil {
		s.mu.Lock()
		notificationSchedule.Retries++
		if notificationSchedule.Retries >= s.maxRetries {
			notificationSchedule.Status = "DEAD"
		} else {
			notificationSchedule.Status = "FAILED"
			notificationSchedule.NextAttemptAt = time.Now().Add(time.Duration(notificationSchedule.Retries) * time.Minute).Unix()
			s.ch <- notificationSchedule
		}
		s.mu.Unlock()
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	notificationSchedule.Status = "SUCCESS"
}

func (s *NotificationScheduler) AddNotificationToScheduler(notification *domain.Notification) {
	notificationSchedule := s.AddNotificationSchedule(notification)

	s.ch <- notificationSchedule
}

// pre-instantiate all channels
func GetChannelFactory(channel utils.ChannelConst) domain.IChannel {
	switch channel {
	case utils.LogChannel:
		return channels.NewLogChannel()
	default:
		fmt.Println("channel not exist")
		return nil
	}
}
