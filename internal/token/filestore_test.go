package token

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/crypto"
)

func TestFileStore(t *testing.T) {
	c, _ := crypto.New("secret")
	s := NewFileStore(t.TempDir(), c)
	ctx := context.Background()

	if _, err := s.Get(ctx, "me"); !errors.Is(err, port.ErrUnauthenticated) {
		t.Fatalf("err = %v", err)
	}
	if err := s.Save(ctx, "Me", "ghp_abc"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(s.file("me"))
	if strings.Contains(string(raw), "ghp_abc") {
		t.Fatal("token is stored in plain text")
	}
	got, err := s.Get(ctx, "me")
	if err != nil || got != "ghp_abc" {
		t.Fatalf("got = %q, err = %v", got, err)
	}
}
