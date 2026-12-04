package authorizationpg

import (
	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	identitiespg "github.com/Johncode248/Movie-Personalizer/project/common/identities"
)

type LoginTransaction struct {
	Account  *accountspg.Account
	Identity *identitiespg.Identity
	Session  *SessionTransaction
}

func NewLoginTransaction() *LoginTransaction {
	account := &accountspg.Account{}
	return &LoginTransaction{
		Account:  account,
		Identity: &identitiespg.Identity{},
		Session:  NewSessionTransaction(account),
	}
}
