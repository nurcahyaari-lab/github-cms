// Package media uploads images to the blog repo.
package media

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// types are the image types that can be uploaded, by detected content type.
// SVG is left out: it can carry scripts.
var types = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

type Service struct {
	gh  port.GitHub
	now func() time.Time
	// mu runs one upload at a time: two commits at once would race on the branch.
	mu sync.Mutex
}

func NewService(gh port.GitHub) *Service {
	return &Service{gh: gh, now: time.Now}
}

func (s *Service) Upload(ctx context.Context, data []byte) (string, error) {
	switch {
	case len(data) == 0:
		return "", fmt.Errorf("%w: the file is empty", port.ErrInvalid)
	case len(data) > port.MaxUploadSize:
		return "", fmt.Errorf("%w: images can be at most %d MB", port.ErrInvalid, port.MaxUploadSize>>20)
	}
	ext, ok := types[http.DetectContentType(data)]
	if !ok {
		return "", fmt.Errorf("%w: only PNG, JPEG, GIF and WebP images can be uploaded", port.ErrInvalid)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now().UTC()
	p := path.Join(port.UploadsDir, now.Format("2006/01"), strconv.FormatInt(now.UnixMilli(), 10)+ext)
	if err := s.gh.Commit(ctx, "Upload "+path.Base(p), []port.File{{Path: p, Content: data}}); err != nil {
		return "", err
	}
	return "/" + p, nil
}

func (s *Service) File(ctx context.Context, p string) ([]byte, error) {
	p = path.Clean(p)
	if !strings.HasPrefix(p, port.UploadsDir+"/") {
		return nil, fmt.Errorf("%w: %s", port.ErrNotFound, p)
	}
	return s.gh.File(ctx, p)
}
