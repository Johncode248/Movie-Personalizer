package redisdb

import (
	"context"
	stderrors "errors"
	"math"
	"time"

	"github.com/redis/go-redis/v9"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type TrendingStore struct {
	rdb *Client
}

func NewTrendingStore(rdb *Client) *TrendingStore {
	return &TrendingStore{rdb: rdb}
}

const (
	trendingWindowHours = 24
	trendingBucketTTL   = 48 * time.Hour
	trendingCacheTTL    = time.Minute
	trendingCacheKey    = "trending:current"
	trendingHourDecay   = 0.9
	hourLayout          = "2006010215"
)

func trendingBucket(t time.Time) string {
	return "trending:" + t.UTC().Format(hourLayout)
}

func (s *TrendingStore) Hit(ctx context.Context, ref mediapg.ItemRef, score float64, at time.Time) error {
	if score == 0 {
		return nil
	}
	key := trendingBucket(at)
	pipe := s.rdb.Pipeline()
	pipe.ZIncrBy(ctx, key, score, ref.Key())
	pipe.Expire(ctx, key, trendingBucketTTL)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *TrendingStore) Trending(ctx context.Context, limit int) ([]mediapg.ItemRef, error) {
	exists, err := s.rdb.Exists(ctx, trendingCacheKey).Result()
	if err != nil {
		return nil, err
	}
	if exists == 0 {
		if err := s.rebuildTrending(ctx); err != nil {
			return nil, err
		}
	}
	members, err := s.rdb.ZRevRange(ctx, trendingCacheKey, 0, int64(limit-1)).Result()
	if err != nil && !stderrors.Is(err, redis.Nil) {
		return nil, err
	}
	out := make([]mediapg.ItemRef, 0, len(members))
	for _, m := range members {
		if ref, err := mediapg.ParseItemKey(m); err == nil {
			out = append(out, ref)
		}
	}
	return out, nil
}

func (s *TrendingStore) rebuildTrending(ctx context.Context) error {
	now := time.Now()
	store := &redis.ZStore{}
	for age := range trendingWindowHours {
		store.Keys = append(store.Keys, trendingBucket(now.Add(-time.Duration(age)*time.Hour)))
		store.Weights = append(store.Weights, math.Pow(trendingHourDecay, float64(age)))
	}
	pipe := s.rdb.Pipeline()
	pipe.ZUnionStore(ctx, trendingCacheKey, store)
	pipe.Expire(ctx, trendingCacheKey, trendingCacheTTL)
	_, err := pipe.Exec(ctx)
	return err
}
