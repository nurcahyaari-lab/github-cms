// Package article manages markdown documents: blog posts and static pages.
package article

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// Service manages one kind of article: posts or pages.
// Every change commits the markdown file with the parts of the blog it changes, in
// one commit. It reads only that article and the index, never every article.
type Service struct {
	repo port.Repository[port.Article]
	site port.Publisher
	kind port.ArticleKind
	now  func() time.Time
}

func NewService(repo port.Repository[port.Article], site port.Publisher, kind port.ArticleKind) *Service {
	return &Service{repo: repo, site: site, kind: kind, now: func() time.Time { return time.Now().UTC() }}
}

// List returns articles without their bodies, newest first.
func (s *Service) List(ctx context.Context) ([]port.Article, error) {
	idx, err := s.site.Index(ctx)
	if err != nil {
		return nil, err
	}
	items := slices.Clone(idx.Articles(s.kind))
	sort.SliceStable(items, func(i, j int) bool { return items[i].IsNewerThan(items[j]) })
	return items, nil
}

func (s *Service) Get(ctx context.Context, slug string) (port.Article, error) {
	return s.repo.Get(ctx, slug)
}

func (s *Service) Create(ctx context.Context, a port.Article) (port.Article, error) {
	a.Normalize()
	if err := a.Validate(); err != nil {
		return a, err
	}
	if err := a.PrepareNew(s.kind, s.now()); err != nil {
		return a, err
	}

	_, err := s.repo.Get(ctx, a.Slug)
	if err == nil {
		return a, fmt.Errorf("%w: %s %q", port.ErrConflict, s.kind, a.Slug)
	}
	if !errors.Is(err, port.ErrNotFound) {
		return a, err
	}
	return a, s.save(ctx, "Add", a)
}

// Update replaces an article. The slug can't change because it is the file name.
func (s *Service) Update(ctx context.Context, slug string, a port.Article) (port.Article, error) {
	a.Normalize()
	if err := a.Validate(); err != nil {
		return a, err
	}

	old, err := s.find(ctx, slug)
	if err != nil {
		return a, err
	}
	a.Revise(old, s.now())
	return a, s.save(ctx, "Update", a)
}

func (s *Service) Delete(ctx context.Context, slug string) error {
	old, err := s.find(ctx, slug)
	if err != nil {
		return err
	}
	return s.site.PublishArticle(ctx, fmt.Sprintf("Delete %s: %s", s.kind, old.Title), port.ArticleChange{
		Kind: s.kind,
		Slug: slug,
		File: s.repo.DeleteFileFor(slug),
	})
}

// find reads one article.
func (s *Service) find(ctx context.Context, slug string) (port.Article, error) {
	a, err := s.repo.Get(ctx, slug)
	if errors.Is(err, port.ErrNotFound) {
		return a, fmt.Errorf("%w: %s %q", port.ErrNotFound, s.kind, slug)
	}
	return a, err
}

// save commits a's markdown file together with the parts of the blog it changes.
func (s *Service) save(ctx context.Context, action string, a port.Article) error {
	file, err := s.repo.FileFor(a)
	if err != nil {
		return err
	}
	return s.site.PublishArticle(ctx, fmt.Sprintf("%s %s: %s", action, s.kind, a.Title), port.ArticleChange{
		Kind:    s.kind,
		Slug:    a.Slug,
		Article: &a,
		File:    file,
	})
}
