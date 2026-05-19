package domain

import (
	"time"

	"sliceLLDInterview/utils"
)

// Event is the envelope for any domain-level notification emitted from the
// system (state transitions, refund requests, etc.). Payload holds the
// type-specific attributes so a single Event shape can carry all flavours.
type Event struct {
	ID        string
	Type      utils.EventType
	Payload   map[string]any
	CreatedAt time.Time
}
