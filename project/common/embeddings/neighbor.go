package embeddingspg

import mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"

type Neighbor struct {
	TMDBId     int               `gorm:"column:tmdb_id"`
	MediaType  mediapg.MediaType `gorm:"column:media_type"`
	Similarity float64           `gorm:"column:similarity"`
}

func (Neighbor) TableName() string { return "embeddings" }

func (n Neighbor) Item() mediapg.ItemRef {
	return mediapg.ItemRef{TMDBId: n.TMDBId, MediaType: n.MediaType}
}
