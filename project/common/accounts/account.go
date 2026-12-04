package accountspg

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	Id         uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email      string    `json:"email" gorm:"not null"`
	Name       string    `json:"name" gorm:"not null"`
	CreateTime time.Time `json:"create_time" gorm:"autoCreateTime"`
}

func (Account) TableName() string { return "accounts" }
