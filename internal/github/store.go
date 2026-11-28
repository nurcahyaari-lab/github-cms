package github

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/codec"
)

// Store keeps entities of type T as files in one dir of the repo.
// Each entity is stored at <dir>/<key><ext>. It reads from GitHub, and builds the
// file changes for writes; the caller commits them.
type Store[T port.Entity] struct {
	gh    port.GitHub
	codec codec.Codec[T]
	dir   string
	ext   string
}

func NewStore[T port.Entity](gh port.GitHub, c codec.Codec[T], dir, ext string) *Store[T] {
	return &Store[T]{gh: gh, codec: c, dir: dir, ext: ext}
}

func (s *Store[T]) path(key string) string {
	return path.Join(s.dir, key+s.ext)
}

func (s *Store[T]) List(ctx context.Context) ([]T, error) {
	files, err := s.gh.Dir(ctx, s.dir)
	if err != nil {
		return nil, err
	}

	out := make([]T, 0, len(files))
	for _, f := range files {
		name := path.Base(f.Path)
		if !strings.HasSuffix(name, s.ext) {
			continue
		}
		v, err := s.codec.Decode(strings.TrimSuffix(name, s.ext), f.Content)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", f.Path, err)
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Store[T]) Get(ctx context.Context, key string) (T, error) {
	data, err := s.gh.File(ctx, s.path(key))
	if err != nil {
		var zero T
		return zero, err
	}
	return s.codec.Decode(key, data)
}

func (s *Store[T]) FileFor(v T) (port.File, error) {
	data, err := s.codec.Encode(v)
	return port.File{Path: s.path(v.Key()), Content: data}, err
}

func (s *Store[T]) DeleteFileFor(key string) port.File {
	return port.File{Path: s.path(key), Delete: true}
}
