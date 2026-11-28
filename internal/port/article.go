package port

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nurcahyaari/github-cms/pkg/slug"
)

// ArticleKind is the kind of an article: a blog post or a static page.
type ArticleKind string

const (
	PostKind ArticleKind = "post"
	PageKind ArticleKind = "page"
)

// ReservedSlugs can't be used for pages, because the blog uses these URLs.
var ReservedSlugs = []string{
	"index",
	"404",
	"about",
	"projects",
	"archive",
	"tags",
	"posts",
	"assets",
	UploadsDir,
	"content",
	"feed",
}

// Article is a markdown document. It is used for both blog posts and static pages.
// Slug comes from the file name, so it is not written to the front matter.
// The JSON form is the article's entry in the Index, so it has no body.
type Article struct {
	Slug    string    `yaml:"-" json:"slug"`
	Title   string    `yaml:"title" json:"title"`
	Summary string    `yaml:"summary,omitempty" json:"summary,omitempty"`
	Tags    []string  `yaml:"tags,omitempty" json:"tags,omitempty"`
	Draft   bool      `yaml:"draft,omitempty" json:"draft,omitempty"`
	Date    time.Time `yaml:"date" json:"date"`
	Updated time.Time `yaml:"updated,omitempty" json:"updated,omitzero"`
	Body    string    `yaml:"-" json:"-"`
}

func (a Article) Key() string { return a.Slug }

// Normalize trims the text fields and drops empty tags.
func (a *Article) Normalize() {
	a.Title = strings.TrimSpace(a.Title)
	a.Summary = strings.TrimSpace(a.Summary)

	var tags []string
	for _, t := range a.Tags {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	a.Tags = tags
}

// Validate checks the fields every article needs.
func (a Article) Validate() error {
	if a.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalid)
	}
	return nil
}

// PrepareNew gets a new article ready to save: it picks the slug (from the given
// slug, or else from the title) and sets the date to now when it is empty.
func (a *Article) PrepareNew(kind ArticleKind, now time.Time) error {
	a.Slug = slug.Make(a.Slug)
	if a.Slug == "" {
		a.Slug = slug.Make(a.Title)
	}
	if a.Slug == "" {
		return fmt.Errorf("%w: slug is empty", ErrInvalid)
	}
	if kind == PageKind && slices.Contains(ReservedSlugs, a.Slug) {
		return fmt.Errorf("%w: %q is used by the blog, pick another slug", ErrInvalid, a.Slug)
	}
	if a.Date.IsZero() {
		a.Date = now
	}
	a.Updated = time.Time{}
	return nil
}

// Revise makes a the new version of old: it keeps the slug (the file name), keeps
// the date when a has none, and records when it was updated.
func (a *Article) Revise(old Article, now time.Time) {
	a.Slug = old.Slug
	if a.Date.IsZero() {
		a.Date = old.Date
	}
	a.Updated = now
}

// IsNewerThan reports if a was published after b. Lists are sorted with it.
func (a Article) IsNewerThan(b Article) bool {
	return a.Date.After(b.Date)
}

// IsPublished reports if a is on the blog.
func (a Article) IsPublished() bool { return !a.Draft }

// Published returns the posts on the blog, newest first. Posts with the same date
// are sorted by slug, so the order is the same however items is sorted. The blog
// and its prev/next links use this order.
func Published(items []Article) []Article {
	var out []Article
	for _, a := range items {
		if a.IsPublished() {
			out = append(out, a)
		}
	}
	slices.SortStableFunc(out, newestFirst)
	return out
}

// newestFirst orders articles by date, newest first, then by slug.
func newestFirst(a, b Article) int {
	if c := b.Date.Compare(a.Date); c != 0 {
		return c
	}
	return strings.Compare(a.Slug, b.Slug)
}

// Neighbors returns the slugs of the posts next to slug in a Published list:
// the newer and the older one. They link to it.
func Neighbors(published []Article, slug string) []string {
	i := slices.IndexFunc(published, func(a Article) bool { return a.Slug == slug })
	if i < 0 {
		return nil
	}
	var out []string
	if i > 0 {
		out = append(out, published[i-1].Slug)
	}
	if i+1 < len(published) {
		out = append(out, published[i+1].Slug)
	}
	return out
}

type ArticleService interface {
	List(ctx context.Context) ([]Article, error)
	Get(ctx context.Context, slug string) (Article, error)
	Create(ctx context.Context, a Article) (Article, error)
	Update(ctx context.Context, slug string, a Article) (Article, error)
	Delete(ctx context.Context, slug string) error
}
