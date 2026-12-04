package redisdb

import (
	"context"
	stderrors "errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type EventStream struct {
	rdb *Client
}

func NewEventStream(rdb *Client) *EventStream {
	return &EventStream{rdb: rdb}
}

const (
	EventsStream    = "events:stream"
	EventsGroup     = "event-persisters"
	streamMaxLength = 100_000
)

func (s *EventStream) Publish(ctx context.Context, e eventspg.Event) error {
	return s.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: EventsStream,
		MaxLen: streamMaxLength,
		Approx: true,
		Values: map[string]any{
			"id":         e.Id.String(),
			"account_id": e.AccountId.String(),
			"tmdb_id":    e.Item().TMDBId,
			"media_type": string(e.Item().MediaType),
			"type":       string(e.Type),
			"ts":         e.CreateTime.UnixMilli(),
		},
	}).Err()
}

func (s *EventStream) EnsureGroup(ctx context.Context) error {
	err := s.rdb.XGroupCreateMkStream(ctx, EventsStream, EventsGroup, "0").Err()
	if err != nil && !strings.HasPrefix(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (s *EventStream) ReadEvents(ctx context.Context, consumer string, count int64, block time.Duration) ([]eventspg.StreamMessage, error) {
	streams, err := s.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    EventsGroup,
		Consumer: consumer,
		Streams:  []string{EventsStream, ">"},
		Count:    count,
		Block:    block,
	}).Result()
	if stderrors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []eventspg.StreamMessage
	for _, st := range streams {
		out = append(out, decodeMessages(st.Messages)...)
	}
	return out, nil
}

func (s *EventStream) ClaimStale(ctx context.Context, consumer string, minIdle time.Duration, count int64) ([]eventspg.StreamMessage, error) {
	msgs, _, err := s.rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream:   EventsStream,
		Group:    EventsGroup,
		Consumer: consumer,
		MinIdle:  minIdle,
		Start:    "0-0",
		Count:    count,
	}).Result()
	if err != nil {
		return nil, err
	}
	return decodeMessages(msgs), nil
}

func (s *EventStream) Ack(ctx context.Context, ids ...string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.rdb.XAck(ctx, EventsStream, EventsGroup, ids...).Err()
}

func decodeMessages(msgs []redis.XMessage) []eventspg.StreamMessage {
	out := make([]eventspg.StreamMessage, 0, len(msgs))
	for _, m := range msgs {
		ev, err := decodeEvent(m.Values)
		out = append(out, eventspg.StreamMessage{Id: m.ID, Event: ev, Err: err})
	}
	return out
}

func decodeEvent(v map[string]any) (eventspg.Event, error) {
	field := func(name string) (string, error) {
		s, ok := v[name].(string)
		if !ok {
			return "", fmt.Errorf("missing field %q", name)
		}
		return s, nil
	}

	idRaw, err := field("id")
	if err != nil {
		return eventspg.Event{}, err
	}
	userRaw, err := field("account_id")
	if err != nil {
		return eventspg.Event{}, err
	}
	tmdbRaw, err := field("tmdb_id")
	if err != nil {
		return eventspg.Event{}, err
	}
	mediaRaw, err := field("media_type")
	if err != nil {
		return eventspg.Event{}, err
	}
	typeRaw, err := field("type")
	if err != nil {
		return eventspg.Event{}, err
	}
	tsRaw, err := field("ts")
	if err != nil {
		return eventspg.Event{}, err
	}

	id, err := uuid.Parse(idRaw)
	if err != nil {
		return eventspg.Event{}, fmt.Errorf("bad id: %w", err)
	}
	accountId, err := uuid.Parse(userRaw)
	if err != nil {
		return eventspg.Event{}, fmt.Errorf("bad account_id: %w", err)
	}
	tmdbId, err := strconv.Atoi(tmdbRaw)
	if err != nil {
		return eventspg.Event{}, fmt.Errorf("bad tmdb_id: %w", err)
	}
	mt, err := mediapg.ParseMediaType(mediaRaw)
	if err != nil {
		return eventspg.Event{}, err
	}
	et, err := eventspg.ParseEventType(typeRaw)
	if err != nil {
		return eventspg.Event{}, err
	}
	ms, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil {
		return eventspg.Event{}, fmt.Errorf("bad ts: %w", err)
	}
	return eventspg.Event{
		Id:         id,
		AccountId:  accountId,
		TMDBId:     tmdbId,
		MediaType:  mt,
		Type:       et,
		CreateTime: time.UnixMilli(ms).UTC(),
	}, nil
}
