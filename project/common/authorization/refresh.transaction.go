package authorizationpg

import (
	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	sessionspg "github.com/Johncode248/Movie-Personalizer/project/common/sessions"
)

type RefreshTransaction struct {
	Consumed *sessionspg.Session
	Account  *accountspg.Account
	Session  *SessionTransaction
}

func NewRefreshTransaction() *RefreshTransaction {
	account := &accountspg.Account{}
	return &RefreshTransaction{
		Consumed: &sessionspg.Session{},
		Account:  account,
		Session:  NewSessionTransaction(account),
	}
}
