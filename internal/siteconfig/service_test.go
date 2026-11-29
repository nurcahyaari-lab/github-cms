package siteconfig

import (
	"context"
	"errors"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
)

func TestGetFallback(t *testing.T) {
	s := NewService(fake.NewRepo[port.SiteConfig](), &fake.Publisher{}, DefaultForOwner)
	c, err := s.Get(port.WithOwner(context.Background(), "me"))
	if err != nil || c.Title != "me" || c.URL != "https://me.github.io" {
		t.Fatalf("c = %+v, err = %v", c, err)
	}
}

func TestGetFillsMissingColors(t *testing.T) {
	old := Default("me")
	old.Theme.Dark.Code = "" // configs from older versions have no code color
	s := NewService(fake.NewRepo(old), &fake.Publisher{}, DefaultForOwner)
	c, err := s.Get(context.Background())
	if err != nil || c.Theme.Dark.Code != Default("me").Theme.Dark.Code {
		t.Fatalf("code color = %q, err = %v", c.Theme.Dark.Code, err)
	}
}

func TestUpdate(t *testing.T) {
	site := &fake.Publisher{}
	s := NewService(fake.NewRepo[port.SiteConfig](), site, DefaultForOwner)
	ctx := context.Background()

	bad := Default("me")
	bad.Layout = "spiral"
	if _, err := s.Update(ctx, bad); !errors.Is(err, port.ErrInvalid) {
		t.Fatalf("bad layout: err = %v", err)
	}

	bad = Default("me")
	bad.Theme.Dark.Accent = "red;}body{display:none"
	if _, err := s.Update(ctx, bad); !errors.Is(err, port.ErrInvalid) {
		t.Fatalf("bad color: err = %v", err)
	}

	good := Default("me")
	good.Layout = "list"
	if _, err := s.Update(ctx, good); err != nil {
		t.Fatal(err)
	}
	if site.Content.Config.Layout != "list" || len(site.Files[0]) != 1 {
		t.Fatalf("published %+v", site)
	}
}
