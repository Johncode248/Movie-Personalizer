package authorizationpg

import (
	"time"

	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
)

type SessionResponse struct {
	Account          accountspg.Account `json:"account"`
	AccessToken      string             `json:"access_token"`
	AccessExpiresAt  time.Time          `json:"access_expires_at"`
	RefreshToken     string             `json:"refresh_token"`
	RefreshExpiresAt time.Time          `json:"refresh_expires_at"`
}
