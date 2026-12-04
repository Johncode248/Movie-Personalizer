package mediapg

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

type ItemRef struct {
	TMDBId    int       `json:"tmdb_id"`
	MediaType MediaType `json:"media_type"`
}

func (r ItemRef) Key() string {
	return string(r.MediaType) + ":" + strconv.Itoa(r.TMDBId)
}

func ParseItemKey(key string) (ItemRef, error) {
	kind, id, ok := strings.Cut(key, ":")
	if !ok {
		return ItemRef{}, fmt.Errorf("%w: malformed item key %q", errors.InvalidInput, key)
	}
	mt, err := ParseMediaType(kind)
	if err != nil {
		return ItemRef{}, err
	}
	n, err := strconv.Atoi(id)
	if err != nil || n <= 0 {
		return ItemRef{}, fmt.Errorf("%w: malformed item key %q", errors.InvalidInput, key)
	}
	return ItemRef{TMDBId: n, MediaType: mt}, nil
}
