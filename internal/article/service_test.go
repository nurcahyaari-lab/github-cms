package article

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
)

var now = time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)

func newService(kind port.ArticleKind, posts ...port.Article) (*Service, *fake.Publisher) {
	site := &fake.Publisher{Content: port.Content{Posts: posts}}
	s := NewService(fake.NewRepo(posts...), site, kind)
	s.now = func() time.Time { return now }
	return s, site
}

func TestCreate(t *testing.T) {
	s, site := newService(port.PostKind)
	a, err := s.Create(context.Background(), port.Article{Title: " Hello, World ", Tags: []string{"go", " "}})
	if err != nil {
		t.Fatal(err)
	}
	if a.Slug != "hello-world" || !a.Date.Equal(now) || len(a.Tags) != 1 {
		t.Fatalf("got %+v", a)
	}
	if site.Msgs[0] != "Add post: Hello, World" || len(site.Content.Posts) != 1 {
		t.Fatalf("published %v, content %+v", site.Msgs, site.Content)
	}
	if f := site.Files[0]; len(f) != 1 || f[0].Path != "hello-world" {
		t.Fatalf("files = %+v", f)
	}
}

func TestCreateErrors(t *testing.T) {
	ctx := context.Background()
	posts, _ := newService(port.PostKind, port.Article{Slug: "taken", Title: "Taken"})
	pages, _ := newService(port.PageKind)

	if _, err := posts.Create(ctx, port.Article{}); !errors.Is(err, port.ErrInvalid) {
		t.Errorf("empty title: err = %v", err)
	}
	if _, err := posts.Create(ctx, port.Article{Title: "Taken"}); !errors.Is(err, port.ErrConflict) {
		t.Errorf("duplicate: err = %v", err)
	}
	if _, err := pages.Create(ctx, port.Article{Title: "Archive"}); !errors.Is(err, port.ErrInvalid) {
		t.Errorf("reserved slug: err = %v", err)
	}
}

func TestUpdateKeepsSlugAndDate(t *testing.T) {
	created := now.Add(-time.Hour)
	s, site := newService(port.PostKind, port.Article{Slug: "a", Title: "A", Date: created})
	a, err := s.Update(context.Background(), "a", port.Article{Slug: "b", Title: "A2"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Slug != "a" || !a.Date.Equal(created) || !a.Updated.Equal(now) {
		t.Fatalf("got %+v", a)
	}
	if site.Content.Posts[0].Title != "A2" {
		t.Fatalf("content = %+v", site.Content.Posts)
	}
}

func TestDelete(t *testing.T) {
	s, site := newService(port.PostKind, port.Article{Slug: "a", Title: "A"})
	ctx := context.Background()

	if err := s.Delete(ctx, "missing"); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("missing: err = %v", err)
	}
	if err := s.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if len(site.Content.Posts) != 0 || !site.Files[0][0].Delete {
		t.Fatalf("content = %+v, files = %+v", site.Content, site.Files)
	}
}

func TestPagesUseTheirOwnList(t *testing.T) {
	s, site := newService(port.PageKind)
	if _, err := s.Create(context.Background(), port.Article{Title: "Uses"}); err != nil {
		t.Fatal(err)
	}
	if len(site.Content.Pages) != 1 || len(site.Content.Posts) != 0 {
		t.Fatalf("content = %+v", site.Content)
	}
}

func TestListNewestFirst(t *testing.T) {
	s, _ := newService(port.PostKind,
		port.Article{Slug: "old", Title: "Old", Date: now.Add(-time.Hour)},
		port.Article{Slug: "new", Title: "New", Date: now},
	)
	items, _ := s.List(context.Background())
	if items[0].Slug != "new" {
		t.Fatalf("first = %s", items[0].Slug)
	}
}

func TestCodecRoundTrip(t *testing.T) {
	in := port.Article{Slug: "x", Title: "X", Tags: []string{"a"}, Date: now, Body: "Hello **world**"}
	data, err := Codec{}.Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Codec{}.Decode("x", data)
	if err != nil {
		t.Fatal(err)
	}
	if out.Slug != "x" || out.Title != "X" || out.Body != "Hello **world**\n" || !out.Date.Equal(now) {
		t.Fatalf("got %+v", out)
	}
}
