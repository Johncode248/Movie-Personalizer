package redisdb

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	"github.com/Johncode248/Movie-Personalizer/library/vector"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type ProfileStore struct {
	rdb *Client
}

func NewProfileStore(rdb *Client) *ProfileStore {
	return &ProfileStore{rdb: rdb}
}

const (
	profileTTL      = 90 * 24 * time.Hour
	seenTTL         = profileTTL
	shownTTL        = 6 * time.Hour
	maxWatchRetries = 5
)

func profileKey(id uuid.UUID) string { return "account:vec:" + id.String() }
func seenKey(id uuid.UUID) string    { return "account:seen:" + id.String() }
func shownKey(id uuid.UUID) string   { return "account:shown:" + id.String() }

func (s *ProfileStore) GetProfile(ctx context.Context, accountId uuid.UUID) ([]float32, error) {
	raw, err := s.rdb.Get(ctx, profileKey(accountId)).Bytes()
	if stderrors.Is(err, redis.Nil) {
		return nil, errors.NotFound
	}
	if err != nil {
		return nil, err
	}
	return vector.Decode(raw)
}

func (s *ProfileStore) SetProfile(ctx context.Context, accountId uuid.UUID, v []float32) error {
	return s.rdb.Set(ctx, profileKey(accountId), vector.Encode(v), profileTTL).Err()
}

func (s *ProfileStore) UpdateProfile(ctx context.Context, accountId uuid.UUID, update func(current []float32) []float32) error {
	key := profileKey(accountId)
	for range maxWatchRetries {
		err := s.rdb.Watch(ctx, func(tx *redis.Tx) error {
			var current []float32
			raw, err := tx.Get(ctx, key).Bytes()
			switch {
			case err == nil:
				if current, err = vector.Decode(raw); err != nil {
					return err
				}
			case !stderrors.Is(err, redis.Nil):
				return err
			}
			next := update(current)
			if next == nil {
				return nil
			}
			_, err = tx.TxPipelined(ctx, func(p redis.Pipeliner) error {
				p.Set(ctx, key, vector.Encode(next), profileTTL)
				return nil
			})
			return err
		}, key)
		if !stderrors.Is(err, redis.TxFailedErr) {
			return err
		}
	}
	return fmt.Errorf("profile update for %s kept conflicting", accountId)
}

func (s *ProfileStore) MarkSeen(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error {
	if len(refs) == 0 {
		return nil
	}
	key := seenKey(accountId)
	pipe := s.rdb.Pipeline()
	pipe.SAdd(ctx, key, keys(refs)...)
	pipe.Expire(ctx, key, seenTTL)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *ProfileStore) Forget(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error {
	if len(refs) == 0 {
		return nil
	}
	return s.rdb.SRem(ctx, seenKey(accountId), keys(refs)...).Err()
}

func (s *ProfileStore) ClearProfile(ctx context.Context, accountId uuid.UUID) error {
	return s.rdb.Del(ctx, profileKey(accountId)).Err()
}

func (s *ProfileStore) MarkShown(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error {
	if len(refs) == 0 {
		return nil
	}
	key := shownKey(accountId)
	pipe := s.rdb.Pipeline()
	pipe.SAdd(ctx, key, keys(refs)...)
	pipe.Expire(ctx, key, shownTTL)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *ProfileStore) Unseen(ctx context.Context, accountId uuid.UUID, refs []mediapg.ItemRef) ([]mediapg.ItemRef, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	members := keys(refs)
	pipe := s.rdb.Pipeline()
	seen := pipe.SMIsMember(ctx, seenKey(accountId), members...)
	shown := pipe.SMIsMember(ctx, shownKey(accountId), members...)
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}
	seenFlags, shownFlags := seen.Val(), shown.Val()

	out := make([]mediapg.ItemRef, 0, len(refs))
	for i, ref := range refs {
		if !seenFlags[i] && !shownFlags[i] {
			out = append(out, ref)
		}
	}
	return out, nil
}

func keys(refs []mediapg.ItemRef) []any {
	out := make([]any, len(refs))
	for i, r := range refs {
		out[i] = r.Key()
	}
	return out
}

func (s *ProfileStore) Seen(ctx context.Context, accountId uuid.UUID) ([]mediapg.ItemRef, error) {
	members, err := s.rdb.SMembers(ctx, seenKey(accountId)).Result()
	if err != nil {
		return nil, err
	}
	refs := make([]mediapg.ItemRef, 0, len(members))
	for _, member := range members {
		ref, err := mediapg.ParseItemKey(member)
		if err != nil {
			continue
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func (s *ProfileStore) DeleteAll(ctx context.Context, accountId uuid.UUID) error {
	return s.rdb.Del(ctx, profileKey(accountId), seenKey(accountId), shownKey(accountId)).Err()
}
