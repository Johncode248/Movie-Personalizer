package authorization

import (
	"context"
	stderrors "errors"

	"github.com/google/uuid"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
)

func (s *Service) Authenticate(ctx context.Context, accessToken string) (uuid.UUID, error) {
	id, err := s.issuer.Verify(accessToken)
	if err != nil {
		return uuid.Nil, errors.Unauthorized
	}
	if _, err := s.accounts.GetById(ctx, id); err != nil {
		if stderrors.Is(err, errors.NotFound) {
			return uuid.Nil, errors.Unauthorized
		}
		return uuid.Nil, err
	}
	return id, nil
}
