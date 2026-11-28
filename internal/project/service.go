// Package project manages the projects shown on the Projects page (content/projects.json).
package project

import (
	"context"
	"errors"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// Service reads and updates the project list. An update rebuilds the blog.
type Service struct {
	repo port.Repository[port.ProjectList]
	site port.Publisher
	gh   port.GitHub
}

func NewService(repo port.Repository[port.ProjectList], site port.Publisher, gh port.GitHub) *Service {
	return &Service{repo: repo, site: site, gh: gh}
}

// Get returns the project list. A blog without one gets an empty list.
func (s *Service) Get(ctx context.Context) (port.ProjectList, error) {
	l, err := s.repo.Get(ctx, port.ProjectsKey)
	if errors.Is(err, port.ErrNotFound) {
		return port.ProjectList{}, nil
	}
	return l, err
}

func (s *Service) Update(ctx context.Context, l port.ProjectList) (port.ProjectList, error) {
	l.Normalize()
	content, err := s.site.Load(ctx)
	if err != nil {
		return l, err
	}
	content.Projects = l

	file, err := s.repo.FileFor(l)
	if err != nil {
		return l, err
	}
	return l, s.site.Publish(ctx, "Update projects", content, file)
}

// ImportFromGitHub adds your pinned (or most starred) repos to the saved list.
func (s *Service) ImportFromGitHub(ctx context.Context) (port.ProjectList, error) {
	l, err := s.Get(ctx)
	if err != nil {
		return l, err
	}
	repos, err := s.gh.FeaturedRepos(ctx)
	if err != nil {
		return l, err
	}
	l.Merge(repos)
	return l, nil
}
