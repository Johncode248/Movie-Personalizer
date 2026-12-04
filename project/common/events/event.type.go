package eventspg

import (
	"fmt"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

type EventType string

const (
	EventView    EventType = "view"
	EventLike    EventType = "like"
	EventDislike EventType = "dislike"
)

func ParseEventType(s string) (EventType, error) {
	switch t := EventType(s); t {
	case EventView, EventLike, EventDislike:
		return t, nil
	}
	return "", fmt.Errorf("%w: unknown event type %q", errors.InvalidInput, s)
}

func (t EventType) Weight() float32 {
	switch t {
	case EventLike:
		return 1.0
	case EventView:
		return 0.25
	case EventDislike:
		return -0.5
	}
	return 0
}

func (t EventType) TrendingScore() float64 {
	switch t {
	case EventLike:
		return 3
	case EventView:
		return 1
	}
	return 0
}
