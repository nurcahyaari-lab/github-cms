package token

import (
	"context"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// UserSource is a port.TokenSource that reads the saved token of the user in the
// context (see port.WithOwner).
type UserSource struct {
	store port.TokenStore
}

func NewUserSource(store port.TokenStore) *UserSource {
	return &UserSource{store: store}
}

func (s *UserSource) Token(ctx context.Context) (string, error) {
	login := port.OwnerFrom(ctx)
	if login == "" {
		return "", port.ErrUnauthenticated
	}
	return s.store.Get(ctx, login)
}
