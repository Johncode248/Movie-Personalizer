package profile

import (
	"context"

	"github.com/google/uuid"

	eventspg "github.com/Johncode248/Movie-Personalizer/project/common/events"
	favoritespg "github.com/Johncode248/Movie-Personalizer/project/common/favorites"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Events interface {
	List(ctx context.Context, accountId uuid.UUID, typ eventspg.EventType, limit int) ([]eventspg.Event, error)
	Count(ctx context.Context, accountId uuid.UUID, typ eventspg.EventType) (int, error)
}

type Favorites interface {
	List(ctx context.Context, accountId uuid.UUID, limit, offset int) ([]favoritespg.Favorite, error)
	Count(ctx context.Context, accountId uuid.UUID) (int, error)
}

type Hydrator interface {
	Hydrate(ctx context.Context, refs []mediapg.ItemRef) []mediapg.Media
}

type Service struct {
	events    Events
	favorites Favorites
	hydrator  Hydrator
}

func NewService(events Events, favorites Favorites, hydrator Hydrator) *Service {
	return &Service{events: events, favorites: favorites, hydrator: hydrator}
}
