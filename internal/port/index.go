package port

import (
	"slices"
	"strings"
)

// IndexKey is the file name of the article index (content/index.json).
const IndexKey = "index"

// Index lists every post and page without its body. The blog's listings (home,
// archive, tags, menu) are built from it, so saving one article doesn't read all
// the others. Each publish writes it with the article files.
type Index struct {
	Posts []Article `json:"posts"`
	Pages []Article `json:"pages"`
}

func (Index) Key() string { return IndexKey }

// NewIndex builds the index of c. Posts are newest first and pages by slug, so
// the file only changes when an article does.
func NewIndex(c Content) Index {
	strip := func(items []Article) []Article {
		out := make([]Article, len(items))
		for i, a := range items {
			a.Body = ""
			out[i] = a
		}
		return out
	}
	idx := Index{Posts: strip(c.Posts), Pages: strip(c.Pages)}
	slices.SortStableFunc(idx.Posts, newestFirst)
	slices.SortStableFunc(idx.Pages, func(a, b Article) int { return strings.Compare(a.Slug, b.Slug) })
	return idx
}

// Articles returns the posts or the pages.
func (idx Index) Articles(kind ArticleKind) []Article {
	if kind == PageKind {
		return idx.Pages
	}
	return idx.Posts
}

// Content returns the index as content without bodies, for c's config, profile and projects.
func (idx Index) Content(c Content) Content {
	c.Posts = slices.Clone(idx.Posts)
	c.Pages = slices.Clone(idx.Pages)
	return c
}
