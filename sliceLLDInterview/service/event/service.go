package event

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sliceLLDInterview/domain"
	"sliceLLDInterview/utils"
)

const eventChanBuffer = 256

type PublishInput struct {
	Type    utils.EventType
	Payload map[string]any
}

// Service is a single-writer/multi-reader event store. Producers publish
// events via a buffered channel; a dedicated consumer goroutine drains the
// channel into the in-memory map. This keeps publishers cheap and serialises
// all writes into the map through one goroutine, while the mutex still guards
// concurrent reads against that single writer.
type Service struct {
	mutex     sync.RWMutex
	events    map[string]*domain.Event
	eventChan chan *domain.Event
}

func NewService() *Service {
	eventService := &Service{
		events:    make(map[string]*domain.Event),
		eventChan: make(chan *domain.Event, eventChanBuffer),
	}
	go eventService.consume()
	return eventService
}

// Publish builds the Event and pushes it on the channel. Callers get the
// fully-constructed event back (handy for logging/correlation) but must not
// assume it is already persisted in the map.
func (eventService *Service) Publish(input PublishInput) *domain.Event {
	event := &domain.Event{
		ID:        uuid.NewString(),
		Type:      input.Type,
		Payload:   input.Payload,
		CreatedAt: time.Now(),
	}
	eventService.eventChan <- event
	return event
}

func (eventService *Service) Get(eventID string) (*domain.Event, error) {
	eventService.mutex.RLock()
	defer eventService.mutex.RUnlock()

	event, exists := eventService.events[eventID]
	if !exists {
		return nil, fmt.Errorf("event %s not found", eventID)
	}
	return event, nil
}

func (eventService *Service) List() []*domain.Event {
	eventService.mutex.RLock()
	defer eventService.mutex.RUnlock()

	events := make([]*domain.Event, 0, len(eventService.events))
	for _, event := range eventService.events {
		events = append(events, event)
	}
	return events
}

// consume is the single writer into the events map. It terminates only when
// the channel is closed, which we do not do today (Service lives for the
// lifetime of the process).
func (eventService *Service) consume() {
	for event := range eventService.eventChan {
		eventService.mutex.Lock()
		eventService.events[event.ID] = event
		eventService.mutex.Unlock()
	}
}
