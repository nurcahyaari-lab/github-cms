// Package fake has in-memory adapters for tests.
package fake

import (
	"context"
	"fmt"
	"sort"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// Repo is an in-memory port.Repository.
type Repo[T port.Entity] struct {
	items map[string]T
}

func NewRepo[T port.Entity](items ...T) *Repo[T] {
	r := &Repo[T]{items: map[string]T{}}
	for _, v := range items {
		r.items[v.Key()] = v
	}
	return r
}

func (r *Repo[T]) List(context.Context) ([]T, error) {
	keys := make([]string, 0, len(r.items))
	for k := range r.items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]T, 0, len(keys))
	for _, k := range keys {
		out = append(out, r.items[k])
	}
	return out, nil
}

func (r *Repo[T]) Get(ctx context.Context, key string) (T, error) {
	v, ok := r.items[key]
	if !ok {
		return v, fmt.Errorf("%w: %s", port.ErrNotFound, key)
	}
	return v, nil
}

func (r *Repo[T]) FileFor(v T) (port.File, error) {
	return port.File{Path: v.Key(), Content: []byte(fmt.Sprint(v))}, nil
}

func (r *Repo[T]) DeleteFileFor(key string) port.File {
	return port.File{Path: key, Delete: true}
}

// Publisher keeps the content in memory and records every publish.
type Publisher struct {
	Content port.Content
	Msgs    []string
	Files   [][]port.File
}

func (p *Publisher) Load(context.Context) (port.Content, error) {
	c := p.Content
	// Copy the slices, like a real load would.
	c.Posts = append([]port.Article(nil), c.Posts...)
	c.Pages = append([]port.Article(nil), c.Pages...)
	return c, nil
}

func (p *Publisher) Publish(ctx context.Context, msg string, c port.Content, extra ...port.File) error {
	p.Content = c
	p.Msgs = append(p.Msgs, msg)
	p.Files = append(p.Files, extra)
	return nil
}

func (p *Publisher) Index(context.Context) (port.Index, error) {
	return port.NewIndex(p.Content), nil
}

func (p *Publisher) PublishArticle(ctx context.Context, msg string, ch port.ArticleChange) error {
	c, _ := p.Load(ctx)
	c.Apply(ch)
	return p.Publish(ctx, msg, c, ch.File)
}
