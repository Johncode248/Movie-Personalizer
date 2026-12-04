package identitiespg

import "github.com/google/uuid"

type Identity struct {
	AccountId    uuid.UUID `gorm:"type:uuid;primaryKey"`
	PasswordHash string    `gorm:"not null"`
}

func (Identity) TableName() string { return "identities" }
