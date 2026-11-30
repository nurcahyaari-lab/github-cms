package port

import (
	"context"
	"time"
)

// Stats is how many people read the blog in the last Days days.
type Stats struct {
	Days int `json:"days"`
	// Visitors is everyone who came, on any page.
	Visitors int         `json:"visitors"`
	Pages    []PageStats `json:"pages"`
}

// PageStats is how many people read one page of the blog.
type PageStats struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	// Kind is "post", "page" or "" for other pages, like the home page.
	Kind     ArticleKind `json:"kind"`
	Visitors int         `json:"visitors"`
}

// StatsSettings is how visitor counting is set up.
type StatsSettings struct {
	Analytics
	// HasKey reports if the GoatCounter API key is saved. The key itself is never sent back.
	HasKey bool `json:"has_key"`
}

// StatsService reads the visitor counts.
type StatsService interface {
	Settings(ctx context.Context) (StatsSettings, error)
	// UpdateSettings saves the settings. An empty key keeps the saved one; a new key is
	// checked with GoatCounter first.
	UpdateSettings(ctx context.Context, a Analytics, key string) (StatsSettings, error)
	// Stats returns the counts of the last days days, most read pages first.
	Stats(ctx context.Context, days int) (Stats, error)
}

// PageHits is the visitors of one path, as the counting service reports them.
type PageHits struct {
	Path     string
	Title    string
	Visitors int
}

// VisitorCounter is the counting service API (GoatCounter).
type VisitorCounter interface {
	// Total is the visitors of the whole site from start to end.
	Total(ctx context.Context, code, key string, start, end time.Time) (int, error)
	// Hits is the visitors of each path from start to end, most first.
	Hits(ctx context.Context, code, key string, start, end time.Time) ([]PageHits, error)
}
