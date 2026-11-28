package port

import "slices"

// Content is everything the blog is built from.
type Content struct {
	Posts    []Article
	Pages    []Article
	Config   SiteConfig
	Profile  Profile
	Projects ProjectList
}

// Articles returns the posts or the pages.
func (c Content) Articles(kind ArticleKind) []Article {
	if kind == PageKind {
		return c.Pages
	}
	return c.Posts
}

// FindArticle returns the post or page with this slug.
func (c Content) FindArticle(kind ArticleKind, slug string) (Article, bool) {
	i := slices.IndexFunc(c.Articles(kind), func(a Article) bool { return a.Slug == slug })
	if i < 0 {
		return Article{}, false
	}
	return c.Articles(kind)[i], true
}

// PutArticle adds a, or replaces the article with the same slug.
func (c *Content) PutArticle(kind ArticleKind, a Article) {
	c.RemoveArticle(kind, a.Slug)
	c.setArticles(kind, append(c.Articles(kind), a))
}

// RemoveArticle removes the article with this slug, if there is one.
func (c *Content) RemoveArticle(kind ArticleKind, slug string) {
	items := slices.DeleteFunc(slices.Clone(c.Articles(kind)), func(a Article) bool { return a.Slug == slug })
	c.setArticles(kind, items)
}

// ArticleChange is one article saved or deleted, with the markdown file change.
type ArticleChange struct {
	Kind ArticleKind
	Slug string
	// Article is the new version, or nil when the article is deleted.
	Article *Article
	File    File
}

// Apply puts the new version of the article into c, or removes it.
func (c *Content) Apply(ch ArticleChange) {
	if ch.Article == nil {
		c.RemoveArticle(ch.Kind, ch.Slug)
		return
	}
	c.PutArticle(ch.Kind, *ch.Article)
}

func (c *Content) setArticles(kind ArticleKind, items []Article) {
	if kind == PageKind {
		c.Pages = items
	} else {
		c.Posts = items
	}
}
