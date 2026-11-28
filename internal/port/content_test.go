package port

import (
	"errors"
	"testing"
	"time"
)

func TestContentArticles(t *testing.T) {
	var c Content
	c.PutArticle(PostKind, Article{Slug: "a", Title: "A"})
	c.PutArticle(PostKind, Article{Slug: "a", Title: "A2"}) // replaces
	c.PutArticle(PageKind, Article{Slug: "about-me", Title: "About me"})

	if len(c.Posts) != 1 || len(c.Pages) != 1 {
		t.Fatalf("posts = %v, pages = %v", c.Posts, c.Pages)
	}
	if a, ok := c.FindArticle(PostKind, "a"); !ok || a.Title != "A2" {
		t.Fatalf("find = %+v, %v", a, ok)
	}

	c.RemoveArticle(PostKind, "a")
	if _, ok := c.FindArticle(PostKind, "a"); ok {
		t.Fatal("article was not removed")
	}
}

func TestRemoveArticleKeepsTheOriginalList(t *testing.T) {
	posts := []Article{{Slug: "a"}, {Slug: "b"}}
	c := Content{Posts: posts}
	c.RemoveArticle(PostKind, "a")
	if posts[0].Slug != "a" {
		t.Fatal("RemoveArticle changed the caller's slice")
	}
}

func TestArticlePrepareNew(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	a := Article{Title: "Hello, World"}
	if err := a.PrepareNew(PostKind, now); err != nil || a.Slug != "hello-world" || !a.Date.Equal(now) {
		t.Fatalf("a = %+v, err = %v", a, err)
	}

	page := Article{Title: "Archive"}
	if err := page.PrepareNew(PageKind, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("reserved slug: err = %v", err)
	}
}

func TestArticleRevise(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := created.Add(time.Hour)

	a := Article{Slug: "changed", Title: "New title"}
	a.Revise(Article{Slug: "original", Date: created}, now)
	if a.Slug != "original" || !a.Date.Equal(created) || !a.Updated.Equal(now) {
		t.Fatalf("a = %+v", a)
	}
}

func TestWithDefaultsShare(t *testing.T) {
	d := SiteConfig{Share: DefaultShare}
	if got := (SiteConfig{}).WithDefaults(d).Share; len(got) != len(DefaultShare) {
		t.Fatalf("old config without share must get the defaults, got %v", got)
	}
	if got := (SiteConfig{Share: []string{}}).WithDefaults(d).Share; len(got) != 0 {
		t.Fatalf("share turned off must stay off, got %v", got)
	}
}

func TestProfileFillFromUserKeepsValues(t *testing.T) {
	p := Profile{Name: "Mine"}
	p.FillFromUser(User{Login: "me", Name: "GitHub Name", Blog: "me.dev", URL: "https://github.com/me"})
	if p.Name != "Mine" || len(p.Links) != 2 || p.Links[1].URL != "https://me.dev" {
		t.Fatalf("p = %+v", p)
	}
}

func TestSiteConfigValidate(t *testing.T) {
	c := SiteConfig{Title: "Blog", Layout: "grid", Fonts: Fonts{Body: "Inter", Heading: "Inter", Mono: "JetBrains Mono"}}
	c.Theme.Light = Palette{"#fff", "#fff", "#000", "#555", "#06c", "#eee", "#f5f5f5"}
	c.Theme.Dark = c.Theme.Light
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}

	c.URL = "me.github.io"
	if err := c.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("URL without https: err = %v", err)
	}
	c.URL = "https://me.github.io"

	c.Share = []string{"x", "myspace"}
	if err := c.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown share destination: err = %v", err)
	}
	c.Share = []string{"x"}

	c.Theme.Dark.Accent = "red;}"
	if err := c.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unsafe color: err = %v", err)
	}
}
