// Package verification keeps search engine verification files in the blog repo.
package verification

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/nurcahyaari/github-cms/internal/port"
)

var (
	// googleName is the file name Google Search Console gives, like google1234abcd.html.
	googleName = regexp.MustCompile(`^google[0-9a-zA-Z]+\.html$`)
	// googleContent is the whole file: one line that repeats its own name.
	googleContent = regexp.MustCompile(`^google-site-verification: (google[0-9a-zA-Z]+\.html)$`)
)

type Service struct {
	gh port.GitHub
	// mu runs one change at a time: two commits at once would race on the branch.
	mu sync.Mutex
}

func NewService(gh port.GitHub) *Service {
	return &Service{gh: gh}
}

func (s *Service) List(ctx context.Context) ([]string, error) {
	files, err := s.gh.Dir(ctx, "")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		if googleName.MatchString(f.Path) {
			names = append(names, f.Path)
		}
	}
	return names, nil
}

func (s *Service) Upload(ctx context.Context, data []byte) (string, error) {
	if len(data) > port.MaxVerificationSize {
		return "", fmt.Errorf("%w: this is not a Google verification file: it is too big", port.ErrInvalid)
	}
	m := googleContent.FindStringSubmatch(strings.TrimSpace(string(data)))
	if m == nil {
		return "", fmt.Errorf("%w: this is not a Google verification file. Download the HTML file from Google Search Console and upload it as it is", port.ErrInvalid)
	}
	name := m[1]

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.gh.Commit(ctx, "Add Google verification file "+name, []port.File{{Path: name, Content: data}}); err != nil {
		return "", err
	}
	return name, nil
}

func (s *Service) Delete(ctx context.Context, name string) error {
	// Only verification files can be deleted, never other files of the blog.
	if !googleName.MatchString(name) {
		return fmt.Errorf("%w: %s", port.ErrNotFound, name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	names, err := s.List(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(names, name) {
		return fmt.Errorf("%w: %s", port.ErrNotFound, name)
	}
	return s.gh.Commit(ctx, "Remove Google verification file "+name, []port.File{{Path: name, Delete: true}})
}
