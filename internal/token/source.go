package token

import (
	"context"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// UserSource is a port.TokenSource that reads the saved token of one user.
type UserSource struct {
	store port.TokenStore
	login string
}

func NewUserSource(store port.TokenStore, login string) *UserSource {
	return &UserSource{store: store, login: login}
}

func (s *UserSource) Token(ctx context.Context) (string, error) {
	return s.store.Get(ctx, s.login)
}
