// Package siteconfig manages the blog look and feel (content/config.json).
package siteconfig

import (
	"context"
	"errors"
	"strings"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// Service reads and updates the site config. An update rebuilds the blog.
type Service struct {
	repo     port.Repository[port.SiteConfig]
	site     port.Publisher
	fallback port.ConfigDefaults
}

// NewService uses fallback when the repo has no config yet.
func NewService(repo port.Repository[port.SiteConfig], site port.Publisher, fallback port.ConfigDefaults) *Service {
	return &Service{repo: repo, site: site, fallback: fallback}
}

func (s *Service) Get(ctx context.Context) (port.SiteConfig, error) {
	c, err := s.repo.Get(ctx, port.SiteConfigKey)
	if errors.Is(err, port.ErrNotFound) {
		return s.fallback(ctx), nil
	}
	return c.WithDefaults(s.fallback(ctx)), err
}

// Defaults is the config of a new blog.
func (s *Service) Defaults(ctx context.Context) port.SiteConfig {
	return s.fallback(ctx)
}

func (s *Service) Update(ctx context.Context, c port.SiteConfig) (port.SiteConfig, error) {
	c.Normalize()
	if err := c.Validate(); err != nil {
		return c, err
	}
	content, err := s.site.Load(ctx)
	if err != nil {
		return c, err
	}
	content.Config = c

	file, err := s.repo.FileFor(c)
	if err != nil {
		return c, err
	}
	return c, s.site.Publish(ctx, "Update site config", content, file)
}

// DefaultForOwner is the config of a new blog for the user in the context.
func DefaultForOwner(ctx context.Context) port.SiteConfig {
	return Default(port.OwnerFrom(ctx))
}

// Default is the config of a new blog for the GitHub user owner.
func Default(owner string) port.SiteConfig {
	return port.SiteConfig{
		Title:  owner,
		URL:    "https://" + strings.ToLower(owner) + ".github.io",
		Author: owner,
		Links:  []port.Link{{Label: "GitHub", URL: "https://github.com/" + owner}},
		Layout: "list",
		Pages:  []string{"projects", "archive", "tags", "about"},
		Share:  port.DefaultShare,
		Fonts:  port.Fonts{Body: "IBM Plex Mono", Heading: "IBM Plex Mono", Mono: "IBM Plex Mono"},
		Theme: port.Theme{
			// A calm terminal: soft colors for long reading, no pure black or white.
			Light: port.Palette{Background: "#f4f2ec", Surface: "#fbfaf6", Text: "#23261f", Muted: "#5f6459", Accent: "#a8660f", Border: "#dedbd0", Code: "#efece4"},
			Dark:  port.Palette{Background: "#121413", Surface: "#171a19", Text: "#dcdcd2", Muted: "#8f948c", Accent: "#e3b062", Border: "#262a28", Code: "#151817"},
		},
	}
}
