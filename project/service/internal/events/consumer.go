package events

import (
	"context"
	"log/slog"
	"os"
	"time"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const (
	batchSize    = 100
	blockTimeout = 5 * time.Second
	reclaimEvery = 30 * time.Second
	staleAfter   = time.Minute
	retryBackoff = 2 * time.Second
)

type Stream interface {
	EnsureGroup(ctx context.Context) error
	ReadEvents(ctx context.Context, consumer string, count int64, block time.Duration) ([]eventspg.StreamMessage, error)
	ClaimStale(ctx context.Context, consumer string, minIdle time.Duration, count int64) ([]eventspg.StreamMessage, error)
	Ack(ctx context.Context, ids ...string) error
}

type Persister interface {
	Insert(ctx context.Context, e eventspg.Event) error
}

type Trends interface {
	Hit(ctx context.Context, ref mediapg.ItemRef, score float64, at time.Time) error
}

type Consumer struct {
	stream    Stream
	persister Persister
	trends    Trends
	name      string
	log       *slog.Logger
}

func NewConsumer(stream Stream, persister Persister, trends Trends, log *slog.Logger) *Consumer {
	host, err := os.Hostname()
	if err != nil {
		host = "worker"
	}
	return &Consumer{
		stream:    stream,
		persister: persister,
		trends:    trends,
		name:      host,
		log:       log,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	if err := c.stream.EnsureGroup(ctx); err != nil {
		return err
	}
	c.log.Info("event consumer started", slog.String("consumer", c.name))

	lastReclaim := time.Time{}
	for ctx.Err() == nil {
		if time.Since(lastReclaim) >= reclaimEvery {
			lastReclaim = time.Now()
			c.reclaim(ctx)
		}

		msgs, err := c.stream.ReadEvents(ctx, c.name, batchSize, blockTimeout)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			c.log.Error("read events failed", slog.Any("error", err))
			sleep(ctx, retryBackoff)
			continue
		}
		c.handleAll(ctx, msgs)
	}
	c.log.Info("event consumer stopped")
	return nil
}

func (c *Consumer) reclaim(ctx context.Context) {
	msgs, err := c.stream.ClaimStale(ctx, c.name, staleAfter, batchSize)
	if err != nil {
		if ctx.Err() == nil {
			c.log.Error("claim stale events failed", slog.Any("error", err))
		}
		return
	}
	if len(msgs) > 0 {
		c.log.Warn("reclaimed stale events", slog.Int("count", len(msgs)))
		c.handleAll(ctx, msgs)
	}
}

func (c *Consumer) handleAll(ctx context.Context, msgs []eventspg.StreamMessage) {
	for _, m := range msgs {
		c.handle(ctx, m)
	}
}

func (c *Consumer) handle(ctx context.Context, m eventspg.StreamMessage) {
	if m.Err != nil {
		c.log.Error("dropping malformed event", slog.String("stream_id", m.Id), slog.Any("error", m.Err))
		c.ack(ctx, m.Id)
		return
	}
	if err := c.persister.Insert(ctx, m.Event); err != nil {
		c.log.Error("persist event failed, will retry",
			slog.String("stream_id", m.Id), slog.String("event_id", m.Event.Id.String()), slog.Any("error", err))
		return
	}
	if err := c.trends.Hit(ctx, m.Event.Item(), m.Event.Type.TrendingScore(), m.Event.CreateTime); err != nil {
		c.log.Warn("trending update failed", slog.Any("error", err))
	}
	c.ack(ctx, m.Id)
	c.log.Debug("event persisted", slog.String("event_id", m.Event.Id.String()), slog.String("type", string(m.Event.Type)))
}

func (c *Consumer) ack(ctx context.Context, id string) {
	if err := c.stream.Ack(ctx, id); err != nil {
		c.log.Error("ack failed", slog.String("stream_id", id), slog.Any("error", err))
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
