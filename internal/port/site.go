package port

import (
	"context"
	"time"
)

type Repo struct {
	Name          string
	DefaultBranch string
	URL           string
}

// Pages is the GitHub Pages setup of the repo.
type Pages struct {
	URL string
	// BuildType is "legacy" when Pages serves files from a branch, or "workflow" for GitHub Actions.
	BuildType string
	Branch    string
	Path      string
}

// Run is a GitHub Actions workflow run. Pages builds also show up as runs.
type Run struct {
	Status     string
	Conclusion string
	URL        string
	CreatedAt  time.Time
}

type SiteStatus struct {
	Repo        *Repo
	Pages       *Pages
	LastRun     *Run
	Provisioned bool
}

// Font is a Google Font the blog can use.
type Font struct {
	Name     string `json:"name"`
	Category string `json:"category"` // serif, sans-serif or monospace
}

// Renderer turns content into the static blog: HTML, CSS and JS files.
type Renderer interface {
	// Render builds every file of the blog. Every article in c needs its body.
	Render(c Content) ([]File, error)
	// RenderPosts builds only what changes when some posts change: the pages of the
	// posts in slugs, the home page, the archive, the tags page and the pages of the
	// tags in tags. A post or tag that has no page any more comes back as a delete.
	// Only the posts in slugs need a body; the others are only listed.
	RenderPosts(c Content, slugs, tags []string) ([]File, error)
	// RenderPage builds the static page with this slug. It returns no file when the
	// page isn't in the menu. Only that page needs a body.
	RenderPage(c Content, slug string) ([]File, error)
	// Preview renders a sample post with the given config. theme is "light" or "dark".
	Preview(config SiteConfig, theme string) ([]byte, error)
	Fonts() []Font
}

// Publisher builds the blog and commits it.
type Publisher interface {
	// Load reads all content from the repo.
	Load(ctx context.Context) (Content, error)
	// Publish renders c and commits the result together with the extra files, in one commit.
	Publish(ctx context.Context, msg string, c Content, extra ...File) error
	// Index lists every article without its body.
	Index(ctx context.Context) (Index, error)
	// PublishArticle commits one article change with only the parts of the blog it
	// changes, in one commit. It doesn't read the other articles.
	PublishArticle(ctx context.Context, msg string, ch ArticleChange) error
}

// SiteService sets up the <user>.github.io repo and publishes the blog to it.
type SiteService interface {
	Publisher
	Status(ctx context.Context) (SiteStatus, error)
	Provision(ctx context.Context) (SiteStatus, error)
	// Rebuild publishes the blog again from the content in the repo.
	Rebuild(ctx context.Context) error
}
