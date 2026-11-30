// Package stats shows how many people read the blog, and what they read.
package stats

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// MaxDays is the longest period the stats cover.
const MaxDays = 365

type Service struct {
	config  port.SiteConfigService
	site    port.Publisher
	keys    port.TokenStore
	counter port.VisitorCounter
	now     func() time.Time
}

// NewService keeps each user's GoatCounter API key in keys.
func NewService(config port.SiteConfigService, site port.Publisher, keys port.TokenStore, counter port.VisitorCounter) *Service {
	return &Service{config: config, site: site, keys: keys, counter: counter, now: time.Now}
}

func (s *Service) Settings(ctx context.Context) (port.StatsSettings, error) {
	c, err := s.config.Get(ctx)
	if err != nil {
		return port.StatsSettings{}, err
	}
	_, err = s.keys.Get(ctx, port.OwnerFrom(ctx))
	return port.StatsSettings{Analytics: c.Analytics, HasKey: err == nil}, nil
}

func (s *Service) UpdateSettings(ctx context.Context, a port.Analytics, key string) (port.StatsSettings, error) {
	c, err := s.config.Get(ctx)
	if err != nil {
		return port.StatsSettings{}, err
	}
	saved := c.Analytics
	c.Analytics = a
	c.Normalize()
	if err := c.Validate(); err != nil {
		return port.StatsSettings{}, err
	}

	if key = strings.TrimSpace(key); key != "" {
		if c.Analytics.GoatCounter == "" {
			return port.StatsSettings{}, fmt.Errorf("%w: add your GoatCounter code first", port.ErrInvalid)
		}
		// Check the key before it is saved.
		end := s.now()
		if _, err := s.counter.Total(ctx, c.Analytics.GoatCounter, key, end.Add(-time.Hour), end); err != nil {
			return port.StatsSettings{}, err
		}
		if err := s.keys.Save(ctx, port.OwnerFrom(ctx), key); err != nil {
			return port.StatsSettings{}, err
		}
	}

	// The blog only changes when counting does; a new key alone needs no publish.
	if c.Analytics != saved {
		if _, err := s.config.Update(ctx, c); err != nil {
			return port.StatsSettings{}, err
		}
	}
	return s.Settings(ctx)
}

func (s *Service) Stats(ctx context.Context, days int) (port.Stats, error) {
	days = min(max(days, 1), MaxDays)
	c, err := s.config.Get(ctx)
	if err != nil {
		return port.Stats{}, err
	}
	code := c.Analytics.GoatCounter
	if code == "" {
		return port.Stats{}, fmt.Errorf("%w: visitor counting is off", port.ErrInvalid)
	}
	key, err := s.keys.Get(ctx, port.OwnerFrom(ctx))
	if errors.Is(err, port.ErrUnauthenticated) {
		// Not ErrUnauthenticated: that one signs you out of the admin.
		return port.Stats{}, fmt.Errorf("%w: add your GoatCounter API key to see the numbers", port.ErrInvalid)
	}
	if err != nil {
		return port.Stats{}, err
	}

	// Up to the end of this hour, so the visits of the last minutes count.
	end := s.now().Truncate(time.Hour).Add(time.Hour)
	start := end.AddDate(0, 0, -days)
	total, err := s.counter.Total(ctx, code, key, start, end)
	if err != nil {
		return port.Stats{}, err
	}
	hits, err := s.counter.Hits(ctx, code, key, start, end)
	if err != nil {
		return port.Stats{}, err
	}
	idx, err := s.site.Index(ctx)
	if err != nil {
		return port.Stats{}, err
	}
	return port.Stats{Days: days, Visitors: total, Pages: pages(hits, idx, c.Title)}, nil
}

// pages names each page after its article, and adds up the paths that are the
// same page, like /posts/a and /posts/a.html.
func pages(hits []port.PageHits, idx port.Index, siteTitle string) []port.PageStats {
	byPath := map[string]*port.PageStats{}
	var out []*port.PageStats
	for _, h := range hits {
		p := cleanPath(h.Path)
		if ps, ok := byPath[p]; ok {
			ps.Visitors += h.Visitors
			continue
		}
		ps := &port.PageStats{Path: p, Title: strings.TrimSuffix(h.Title, " · "+siteTitle), Visitors: h.Visitors}
		switch slug, isPost := strings.CutPrefix(p, "/posts/"); {
		case p == "/":
			ps.Title = "Home"
		case isPost:
			setArticle(ps, port.PostKind, idx.Posts, slug)
		default:
			setArticle(ps, port.PageKind, idx.Pages, strings.TrimPrefix(p, "/"))
		}
		if ps.Title == "" {
			ps.Title = p
		}
		byPath[p] = ps
		out = append(out, ps)
	}

	res := make([]port.PageStats, len(out))
	for i, ps := range out {
		res[i] = *ps
	}
	slices.SortStableFunc(res, func(a, b port.PageStats) int { return cmp.Compare(b.Visitors, a.Visitors) })
	return res
}

func setArticle(ps *port.PageStats, kind port.ArticleKind, articles []port.Article, slug string) {
	if i := slices.IndexFunc(articles, func(a port.Article) bool { return a.Slug == slug }); i >= 0 {
		ps.Kind, ps.Title = kind, articles[i].Title
	}
}

// cleanPath is the blog URL of a counted path: /posts/a.html and /posts/a/ are /posts/a.
func cleanPath(p string) string {
	p = strings.TrimSuffix(p, ".html")
	p = strings.TrimSuffix(p, "/index")
	if p != "/" {
		p = strings.TrimSuffix(p, "/")
	}
	if p == "" {
		return "/"
	}
	return p
}
