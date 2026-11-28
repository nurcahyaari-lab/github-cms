// Package auth signs the user in with a GitHub personal access token.
package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nurcahyaari/github-cms/internal/port"
)

type Service struct {
	allowed string
	tokens  port.TokenStore
	github  port.GitHubFactory
}

// NewService only lets the GitHub user named allowed sign in.
// github makes the client that checks a token before it is saved.
func NewService(allowed string, tokens port.TokenStore, github port.GitHubFactory) *Service {
	return &Service{allowed: allowed, tokens: tokens, github: github}
}

func (s *Service) Login(ctx context.Context, token string) (port.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return port.User{}, fmt.Errorf("%w: token is required", port.ErrInvalid)
	}

	u, err := s.github.ForToken(token).User(ctx)
	if errors.Is(err, port.ErrUnauthenticated) {
		return u, fmt.Errorf("%w: GitHub rejected the token", port.ErrUnauthenticated)
	}
	if err != nil {
		return u, err
	}
	if !strings.EqualFold(u.Login, s.allowed) {
		return u, fmt.Errorf("%w: %s is not allowed to sign in", port.ErrForbidden, u.Login)
	}
	return u, s.tokens.Save(ctx, u.Login, token)
}

func (s *Service) HasToken(ctx context.Context, login string) bool {
	_, err := s.tokens.Get(ctx, login)
	return err == nil
}
