package authorization

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	identitiespg "github.com/Johncode248/Movie-Personalizer/project/common/identities"
	sessionspg "github.com/Johncode248/Movie-Personalizer/project/common/sessions"
	"github.com/Johncode248/Movie-Personalizer/project/service/internal/credentials"
)

type AccountStore interface {
	Create(ctx context.Context, account *accountspg.Account) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByEmail(ctx context.Context, email string) (accountspg.Account, error)
	GetById(ctx context.Context, id uuid.UUID) (accountspg.Account, error)
}

type IdentityStore interface {
	Create(ctx context.Context, identity *identitiespg.Identity) error
	Get(ctx context.Context, accountId uuid.UUID) (identitiespg.Identity, error)
}

type TokenStore interface {
	Create(ctx context.Context, session *sessionspg.Session) error
	Consume(ctx context.Context, hash string) (sessionspg.Session, error)
	Revoke(ctx context.Context, hash string) error
	RevokeAll(ctx context.Context, accountId uuid.UUID) error
}

type Service struct {
	accounts   AccountStore
	identities IdentityStore
	tokens     TokenStore
	issuer     *credentials.TokenIssuer
	refreshTTL time.Duration
	dummyHash  string
	log        *slog.Logger
}

func NewService(accounts AccountStore, identities IdentityStore, tokens TokenStore, issuer *credentials.TokenIssuer, refreshTTL time.Duration, log *slog.Logger) (*Service, error) {
	dummy, err := credentials.HashPassword(uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("prepare dummy hash: %w", err)
	}
	return &Service{
		accounts:   accounts,
		identities: identities,
		tokens:     tokens,
		issuer:     issuer,
		refreshTTL: refreshTTL,
		dummyHash:  dummy,
		log:        log,
	}, nil
}
