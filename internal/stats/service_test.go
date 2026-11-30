package stats

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/internal/siteconfig"
)

type memKeys map[string]string

func (m memKeys) Get(_ context.Context, login string) (string, error) {
	k, ok := m[login]
	if !ok {
		return "", port.ErrUnauthenticated
	}
	return k, nil
}

func (m memKeys) Save(_ context.Context, login, key string) error {
	m[login] = key
	return nil
}

type fakeCounter struct {
	hits []port.PageHits
}

func (f fakeCounter) Total(_ context.Context, _, key string, _, _ time.Time) (int, error) {
	if key != "good" {
		return 0, port.ErrInvalid
	}
	return 42, nil
}

func (f fakeCounter) Hits(context.Context, string, string, time.Time, time.Time) ([]port.PageHits, error) {
	return f.hits, nil
}

// memConfig keeps the site config in memory and counts the updates.
type memConfig struct {
	port.SiteConfigService
	c       port.SiteConfig
	updates int
}

func (m *memConfig) Get(context.Context) (port.SiteConfig, error) { return m.c, nil }

func (m *memConfig) Update(_ context.Context, c port.SiteConfig) (port.SiteConfig, error) {
	m.c = c
	m.updates++
	return c, nil
}

func newTestService(counter fakeCounter) (*Service, *memConfig, memKeys) {
	config := &memConfig{c: siteconfig.Default("me")}
	config.c.Title = "My Blog"
	site := &fake.Publisher{}
	site.Content.Posts = []port.Article{{Slug: "a", Title: "Post A"}}
	site.Content.Pages = []port.Article{{Slug: "uses", Title: "Uses"}}
	keys := memKeys{}
	return NewService(config, site, keys, counter), config, keys
}

func TestUpdateSettings(t *testing.T) {
	s, config, keys := newTestService(fakeCounter{})
	ctx := port.WithOwner(context.Background(), "me")

	if _, err := s.UpdateSettings(ctx, port.Analytics{GoatCounter: "me.goatcounter.com"}, ""); !errors.Is(err, port.ErrInvalid) {
		t.Fatalf("bad code: err = %v", err)
	}
	if _, err := s.UpdateSettings(ctx, port.Analytics{GoatCounter: "me"}, "bad"); err == nil || keys["me"] != "" {
		t.Fatal("a key GoatCounter refuses must not be saved")
	}

	st, err := s.UpdateSettings(ctx, port.Analytics{GoatCounter: " Me ", ShowViews: true}, "good")
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasKey || st.GoatCounter != "me" || !st.ShowViews || keys["me"] != "good" || config.updates != 1 {
		t.Fatalf("settings = %+v, updates = %d", st, config.updates)
	}

	// A new key alone doesn't publish the blog again.
	if _, err := s.UpdateSettings(ctx, st.Analytics, "good"); err != nil || config.updates != 1 {
		t.Fatalf("updates = %d, err = %v", config.updates, err)
	}
}

func TestStats(t *testing.T) {
	s, _, keys := newTestService(fakeCounter{hits: []port.PageHits{
		{Path: "/", Title: "My Blog", Visitors: 5},
		{Path: "/posts/a", Title: "Post A · My Blog", Visitors: 10},
		{Path: "/posts/a.html", Title: "Post A · My Blog", Visitors: 2},
		{Path: "/uses", Visitors: 1},
		{Path: "/archive", Title: "Archive · My Blog", Visitors: 3},
	}})
	ctx := port.WithOwner(context.Background(), "me")

	if _, err := s.Stats(ctx, 30); !errors.Is(err, port.ErrInvalid) {
		t.Fatalf("counting off: err = %v", err)
	}
	if _, err := s.UpdateSettings(ctx, port.Analytics{GoatCounter: "me"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Stats(ctx, 30); !errors.Is(err, port.ErrInvalid) || errors.Is(err, port.ErrUnauthenticated) {
		t.Fatalf("no key: err = %v", err)
	}

	keys["me"] = "good"
	st, err := s.Stats(ctx, 9999)
	if err != nil {
		t.Fatal(err)
	}
	want := []port.PageStats{
		{Path: "/posts/a", Title: "Post A", Kind: port.PostKind, Visitors: 12},
		{Path: "/", Title: "Home", Visitors: 5},
		{Path: "/archive", Title: "Archive", Visitors: 3},
		{Path: "/uses", Title: "Uses", Kind: port.PageKind, Visitors: 1},
	}
	if st.Days != MaxDays || st.Visitors != 42 || len(st.Pages) != len(want) {
		t.Fatalf("stats = %+v", st)
	}
	for i := range want {
		if st.Pages[i] != want[i] {
			t.Errorf("page %d = %+v, want %+v", i, st.Pages[i], want[i])
		}
	}
}
