package github

import (
	"context"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/codec"
)

type note struct {
	ID   string `json:"-"`
	Text string `json:"text"`
}

func (n note) Key() string { return n.ID }

// memGitHub keeps files in a map.
type memGitHub struct {
	port.GitHub
	files map[string][]byte
}

func (m *memGitHub) File(ctx context.Context, p string) ([]byte, error) {
	if b, ok := m.files[p]; ok {
		return b, nil
	}
	return nil, port.ErrNotFound
}

func (m *memGitHub) Dir(ctx context.Context, dir string) ([]port.File, error) {
	var out []port.File
	for p, b := range m.files {
		if len(p) > len(dir) && p[:len(dir)+1] == dir+"/" {
			out = append(out, port.File{Path: p, Content: b})
		}
	}
	return out, nil
}

func (m *memGitHub) Commit(ctx context.Context, _ string, files []port.File) error {
	for _, f := range files {
		if f.Delete {
			delete(m.files, f.Path)
		} else {
			m.files[f.Path] = f.Content
		}
	}
	return nil
}

func TestStore(t *testing.T) {
	gh := &memGitHub{files: map[string][]byte{"notes/README.txt": []byte("skip me")}}
	s := NewStore(gh, codec.JSON[note]{}, "notes", ".json")
	ctx := context.Background()

	file, err := s.FileFor(note{ID: "a", Text: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	gh.Commit(ctx, "add", []port.File{file})
	if _, ok := gh.files["notes/a.json"]; !ok {
		t.Fatalf("files = %v", gh.files)
	}

	got, err := s.Get(ctx, "a")
	if err != nil || got.Text != "hi" {
		t.Fatalf("got = %+v, err = %v", got, err)
	}

	list, err := s.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, err = %v", list, err)
	}

	gh.Commit(ctx, "rm", []port.File{s.DeleteFileFor("a")})
	if _, err := s.Get(ctx, "a"); err == nil {
		t.Fatal("want not found")
	}
}
