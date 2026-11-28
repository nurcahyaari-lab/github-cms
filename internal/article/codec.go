package article

import (
	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/frontmatter"
)

// Codec stores an article as markdown with YAML front matter.
type Codec struct{}

func (Codec) Encode(a port.Article) ([]byte, error) {
	return frontmatter.Marshal(a, a.Body)
}

func (Codec) Decode(key string, data []byte) (port.Article, error) {
	var a port.Article
	body, err := frontmatter.Unmarshal(data, &a)
	a.Slug, a.Body = key, body
	return a, err
}
