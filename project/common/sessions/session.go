package sessionspg

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	Id         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AccountId  uuid.UUID `gorm:"type:uuid;not null"`
	TokenHash  string    `gorm:"not null"`
	ExpiresAt  time.Time `gorm:"not null"`
	RevokedAt  *time.Time
	CreateTime time.Time `gorm:"autoCreateTime"`
}

func (Session) TableName() string { return "sessions" }
