package media

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// memGitHub keeps committed files in memory. Only Commit and File are used.
type memGitHub struct {
	port.GitHub
	files map[string][]byte
}

func (m *memGitHub) Commit(_ context.Context, _ string, files []port.File) error {
	for _, f := range files {
		m.files[f.Path] = f.Content
	}
	return nil
}

func (m *memGitHub) File(_ context.Context, p string) ([]byte, error) {
	data, ok := m.files[p]
	if !ok {
		return nil, port.ErrNotFound
	}
	return data, nil
}

var png = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func TestUpload(t *testing.T) {
	gh := &memGitHub{files: map[string][]byte{}}
	s := NewService(gh)
	s.now = func() time.Time { return time.UnixMilli(1764316800123) }

	url, err := s.Upload(context.Background(), png)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/uploads/2025/11/1764316800123.png"; url != want {
		t.Fatalf("url = %q, want %q", url, want)
	}
	got, err := s.File(context.Background(), url[1:])
	if err != nil || string(got) != string(png) {
		t.Fatalf("File = %q, %v", got, err)
	}
}

func TestUploadRejectsNonImages(t *testing.T) {
	s := NewService(&memGitHub{files: map[string][]byte{}})
	for name, data := range map[string][]byte{
		"empty": nil,
		"text":  []byte("hello"),
		"svg":   []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
	} {
		if _, err := s.Upload(context.Background(), data); !errors.Is(err, port.ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}
}

func TestFileOnlyReadsUploads(t *testing.T) {
	gh := &memGitHub{files: map[string][]byte{"content/config.json": []byte("{}")}}
	s := NewService(gh)
	for _, p := range []string{"content/config.json", "uploads/../content/config.json"} {
		if _, err := s.File(context.Background(), p); !errors.Is(err, port.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", p, err)
		}
	}
}
