package siteconfig

import (
	"context"
	"errors"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
)

func TestGetFallback(t *testing.T) {
	s := NewService(fake.NewRepo[port.SiteConfig](), &fake.Publisher{}, nil, DefaultForOwner)
	c, err := s.Get(port.WithOwner(context.Background(), "me"))
	if err != nil || c.Title != "me" || c.URL != "https://me.github.io" {
		t.Fatalf("c = %+v, err = %v", c, err)
	}
}

func TestGetFillsMissingColors(t *testing.T) {
	old := Default("me")
	old.Theme.Dark.Code = "" // configs from older versions have no code color
	s := NewService(fake.NewRepo(old), &fake.Publisher{}, nil, DefaultForOwner)
	c, err := s.Get(context.Background())
	if err != nil || c.Theme.Dark.Code != Default("me").Theme.Dark.Code {
		t.Fatalf("code color = %q, err = %v", c.Theme.Dark.Code, err)
	}
}

func TestUpdate(t *testing.T) {
	site := &fake.Publisher{}
	s := NewService(fake.NewRepo[port.SiteConfig](), site, nil, DefaultForOwner)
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

// fakeDiscussions counts how often discussions are set up.
type fakeDiscussions struct{ calls int }

func (f *fakeDiscussions) SetupDiscussions(context.Context) (port.DiscussionTarget, error) {
	f.calls++
	return port.DiscussionTarget{Repo: "me/me.github.io", RepoID: "R_1", Category: "Announcements", CategoryID: "DIC_1"}, nil
}

func TestUpdateDiscussion(t *testing.T) {
	site := &fake.Publisher{}
	gh := &fakeDiscussions{}
	s := NewService(fake.NewRepo[port.SiteConfig](), site, gh, DefaultForOwner)
	ctx := context.Background()

	// Turning comments on sets up GitHub Discussions.
	c := Default("me")
	c.Discussion = port.Discussion{Comments: true, DiscussionTarget: port.DiscussionTarget{Repo: "evil/repo"}}
	saved, err := s.Update(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if gh.calls != 1 || saved.Discussion.Repo != "me/me.github.io" || !site.Content.Config.Discussion.Ready() {
		t.Fatalf("calls = %d, discussion = %+v", gh.calls, saved.Discussion)
	}

	// Saving again keeps the target and doesn't ask GitHub again.
	saved.Discussion.Reactions = true
	saved.Discussion.RepoID = "R_evil"
	if saved, err = s.Update(ctx, saved); err != nil {
		t.Fatal(err)
	}
	if gh.calls != 1 || saved.Discussion.RepoID != "R_1" {
		t.Fatalf("calls = %d, discussion = %+v", gh.calls, saved.Discussion)
	}

	// Comments need the site URL, for the giscus theme.
	saved.URL = ""
	if _, err := s.Update(ctx, saved); !errors.Is(err, port.ErrInvalid) {
		t.Fatalf("no URL: err = %v", err)
	}
}
