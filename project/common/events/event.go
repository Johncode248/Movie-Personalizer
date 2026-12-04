package eventspg

import (
	"time"

	"github.com/google/uuid"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Event struct {
	Id         uuid.UUID         `gorm:"type:uuid;primaryKey"`
	AccountId  uuid.UUID         `gorm:"type:uuid;not null"`
	TMDBId     int               `gorm:"column:tmdb_id;not null"`
	MediaType  mediapg.MediaType `gorm:"not null"`
	Type       EventType         `gorm:"not null"`
	CreateTime time.Time         `gorm:"autoCreateTime"`
}

func (Event) TableName() string { return "events" }

func NewEvent(accountId uuid.UUID, item mediapg.ItemRef, typ EventType) Event {
	return Event{
		Id:         uuid.New(),
		AccountId:  accountId,
		TMDBId:     item.TMDBId,
		MediaType:  item.MediaType,
		Type:       typ,
		CreateTime: time.Now().UTC(),
	}
}

func (e Event) Item() mediapg.ItemRef {
	return mediapg.ItemRef{TMDBId: e.TMDBId, MediaType: e.MediaType}
}
