package embeddingspg

import (
	"time"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

const Dimensions = 768

type Embedding struct {
	TMDBId      int               `gorm:"column:tmdb_id;primaryKey"`
	MediaType   mediapg.MediaType `gorm:"primaryKey"`
	Embedding   Vector            `gorm:"type:vector(768);not null"`
	ContentHash string            `gorm:"not null"`
	UpdateTime  time.Time         `gorm:"autoUpdateTime"`
}

func (Embedding) TableName() string { return "embeddings" }

func NewEmbedding(item mediapg.ItemRef, vector []float32, contentHash string) Embedding {
	return Embedding{
		TMDBId:      item.TMDBId,
		MediaType:   item.MediaType,
		Embedding:   vector,
		ContentHash: contentHash,
	}
}

func (e Embedding) Item() mediapg.ItemRef {
	return mediapg.ItemRef{TMDBId: e.TMDBId, MediaType: e.MediaType}
}
