// Package profile manages the personal information on the About page (content/profile.json).
package profile

import (
	"context"
	"errors"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// Service reads and updates the profile. An update rebuilds the blog.
type Service struct {
	repo port.Repository[port.Profile]
	site port.Publisher
	gh   port.GitHub
}

func NewService(repo port.Repository[port.Profile], site port.Publisher, gh port.GitHub) *Service {
	return &Service{repo: repo, site: site, gh: gh}
}

// Get returns the profile. A blog without one gets an empty profile.
func (s *Service) Get(ctx context.Context) (port.Profile, error) {
	p, err := s.repo.Get(ctx, port.ProfileKey)
	if errors.Is(err, port.ErrNotFound) {
		return port.Profile{}, nil
	}
	return p, err
}

func (s *Service) Update(ctx context.Context, p port.Profile) (port.Profile, error) {
	p.Normalize()
	content, err := s.site.Load(ctx)
	if err != nil {
		return p, err
	}
	content.Profile = p

	file, err := s.repo.FileFor(p)
	if err != nil {
		return p, err
	}
	return p, s.site.Publish(ctx, "Update profile", content, file)
}

// ImportFromGitHub fills the empty fields of the saved profile from the GitHub account.
func (s *Service) ImportFromGitHub(ctx context.Context) (port.Profile, error) {
	p, err := s.Get(ctx)
	if err != nil {
		return p, err
	}
	u, err := s.gh.User(ctx)
	if err != nil {
		return p, err
	}
	p.FillFromUser(u)
	return p, nil
}
