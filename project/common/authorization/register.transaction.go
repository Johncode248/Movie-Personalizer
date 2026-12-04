package authorizationpg

import (
	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	identitiespg "github.com/Johncode248/Movie-Personalizer/project/common/identities"
)

type RegisterTransaction struct {
	Account  *accountspg.Account
	Identity *identitiespg.Identity
	Session  *SessionTransaction
}

func NewRegisterTransaction() *RegisterTransaction {
	account := &accountspg.Account{}
	return &RegisterTransaction{
		Account:  account,
		Identity: &identitiespg.Identity{},
		Session:  NewSessionTransaction(account),
	}
}
