package httptransport

import (
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

type ArticleRequest struct {
	Slug    string     `json:"slug"`
	Title   string     `json:"title"`
	Summary string     `json:"summary"`
	Tags    []string   `json:"tags"`
	Draft   bool       `json:"draft"`
	Date    *time.Time `json:"date"`
	Body    string     `json:"body"`
}

func (req ArticleRequest) article() port.Article {
	a := port.Article{
		Slug:    req.Slug,
		Title:   req.Title,
		Summary: req.Summary,
		Tags:    req.Tags,
		Draft:   req.Draft,
		Body:    req.Body,
	}
	if req.Date != nil {
		a.Date = *req.Date
	}
	return a
}

type ArticleResponse struct {
	Slug    string     `json:"slug"`
	Title   string     `json:"title"`
	Summary string     `json:"summary"`
	Tags    []string   `json:"tags"`
	Draft   bool       `json:"draft"`
	Date    time.Time  `json:"date"`
	Updated *time.Time `json:"updated"`
	Body    string     `json:"body,omitempty"`
}

func newArticleResponse(a port.Article) ArticleResponse {
	res := ArticleResponse{
		Slug:    a.Slug,
		Title:   a.Title,
		Summary: a.Summary,
		Tags:    a.Tags,
		Draft:   a.Draft,
		Date:    a.Date,
		Body:    a.Body,
	}
	if res.Tags == nil {
		res.Tags = []string{}
	}
	if !a.Updated.IsZero() {
		res.Updated = &a.Updated
	}
	return res
}

// newArticleListResponse leaves out the body to keep lists small.
func newArticleListResponse(items []port.Article) []ArticleResponse {
	res := make([]ArticleResponse, len(items))
	for i, a := range items {
		res[i] = newArticleResponse(a)
		res[i].Body = ""
	}
	return res
}
