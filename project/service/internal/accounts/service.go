package accounts

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	accountspg "github.com/Johncode248/Movie-Personalizer/project/common/accounts"
	identitiespg "github.com/Johncode248/Movie-Personalizer/project/common/identities"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

type Repo interface {
	GetById(ctx context.Context, id uuid.UUID) (accountspg.Account, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Identities interface {
	Get(ctx context.Context, accountId uuid.UUID) (identitiespg.Identity, error)
}

type Profiles interface {
	GetProfile(ctx context.Context, accountId uuid.UUID) ([]float32, error)
	SetProfile(ctx context.Context, accountId uuid.UUID, v []float32) error
	Seen(ctx context.Context, accountId uuid.UUID) ([]mediapg.ItemRef, error)
	MarkSeen(ctx context.Context, accountId uuid.UUID, refs ...mediapg.ItemRef) error
	DeleteAll(ctx context.Context, accountId uuid.UUID) error
}

type Service struct {
	repo       Repo
	identities Identities
	profiles   Profiles
	log        *slog.Logger
}

func NewService(repo Repo, identities Identities, profiles Profiles, log *slog.Logger) *Service {
	return &Service{repo: repo, identities: identities, profiles: profiles, log: log}
}
