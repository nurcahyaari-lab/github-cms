package verification

import (
	"context"
	"errors"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// memGitHub keeps the files at the repo root in memory.
type memGitHub struct {
	port.GitHub
	files map[string][]byte
}

func (m *memGitHub) Commit(_ context.Context, _ string, files []port.File) error {
	for _, f := range files {
		if f.Delete {
			delete(m.files, f.Path)
		} else {
			m.files[f.Path] = f.Content
		}
	}
	return nil
}

func (m *memGitHub) Dir(_ context.Context, dir string) ([]port.File, error) {
	var out []port.File
	for p, c := range m.files {
		out = append(out, port.File{Path: p, Content: c})
	}
	return out, nil
}

func TestUploadListDelete(t *testing.T) {
	gh := &memGitHub{files: map[string][]byte{"index.html": []byte("<html>")}}
	s := NewService(gh)
	ctx := context.Background()

	// The browser renamed a second download; the name comes from the content.
	name, err := s.Upload(ctx, []byte("google-site-verification: google1a2b3c4d5e6f7a8b.html\n"))
	if err != nil || name != "google1a2b3c4d5e6f7a8b.html" {
		t.Fatalf("name = %q, err = %v", name, err)
	}
	if string(gh.files[name]) != "google-site-verification: google1a2b3c4d5e6f7a8b.html\n" {
		t.Fatal("the file must be committed as it is")
	}

	names, err := s.List(ctx)
	if err != nil || len(names) != 1 || names[0] != name {
		t.Fatalf("names = %v, err = %v", names, err)
	}

	if err := s.Delete(ctx, name); err != nil {
		t.Fatal(err)
	}
	if _, ok := gh.files[name]; ok {
		t.Fatal("the file must be deleted")
	}
}

func TestUploadRejectsOtherFiles(t *testing.T) {
	s := NewService(&memGitHub{files: map[string][]byte{}})
	for name, data := range map[string]string{
		"empty":     "",
		"html":      "<script>alert(1)</script>",
		"bad name":  "google-site-verification: ../index.html",
		"two lines": "google-site-verification: google1.html\n<script>",
		"too big":   string(make([]byte, port.MaxVerificationSize+1)),
	} {
		if _, err := s.Upload(context.Background(), []byte(data)); !errors.Is(err, port.ErrInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestDeleteOnlyVerificationFiles(t *testing.T) {
	gh := &memGitHub{files: map[string][]byte{"index.html": []byte("<html>")}}
	s := NewService(gh)
	for _, name := range []string{"index.html", "google404.html"} {
		if err := s.Delete(context.Background(), name); !errors.Is(err, port.ErrNotFound) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if _, ok := gh.files["index.html"]; !ok {
		t.Fatal("index.html must stay")
	}
}
