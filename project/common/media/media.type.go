package mediapg

import (
	"fmt"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

type MediaType string

const (
	MediaMovie MediaType = "movie"
	MediaTV    MediaType = "tv"
)

func ParseMediaType(s string) (MediaType, error) {
	switch MediaType(s) {
	case MediaMovie, MediaTV:
		return MediaType(s), nil
	}
	return "", fmt.Errorf("%w: media type must be movie or tv", errors.InvalidInput)
}
