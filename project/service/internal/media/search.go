package media

import (
	"context"
	"fmt"
	"strings"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func (s *Service) Search(ctx context.Context, query string) ([]mediapg.Media, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > maxSearchLength {
		return nil, fmt.Errorf("%w: query must be 1-%d characters", errors.InvalidInput, maxSearchLength)
	}
	return s.source.Search(ctx, query, 1)
}
