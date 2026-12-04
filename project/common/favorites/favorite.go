package favoritespg

import (
	"time"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Favorite struct {
	AccountId  uuid.UUID         `gorm:"type:uuid;primaryKey"`
	TMDBId     int               `gorm:"column:tmdb_id;primaryKey"`
	MediaType  mediapg.MediaType `gorm:"primaryKey"`
	CreateTime time.Time         `gorm:"autoCreateTime"`
}

func (Favorite) TableName() string { return "favorites" }

func (f Favorite) Item() mediapg.ItemRef {
	return mediapg.ItemRef{TMDBId: f.TMDBId, MediaType: f.MediaType}
}
