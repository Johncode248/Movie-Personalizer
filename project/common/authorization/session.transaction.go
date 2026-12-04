package authorizationpg

import (
	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	sessionspg "github.com/Johncode248/Movie-Personalizer/project/common/sessions"
)

type SessionTransaction struct {
	Account  *accountspg.Account
	Session  *sessionspg.Session
	Response *SessionResponse
}

func NewSessionTransaction(account *accountspg.Account) *SessionTransaction {
	return &SessionTransaction{
		Account:  account,
		Session:  &sessionspg.Session{},
		Response: &SessionResponse{},
	}
}
