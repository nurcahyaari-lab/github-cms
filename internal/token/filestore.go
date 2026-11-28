// Package token stores GitHub personal access tokens on disk, encrypted.
package token

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/crypto"
)

// FileStore keeps one encrypted file per user in dir.
type FileStore struct {
	dir    string
	cipher *crypto.Cipher
}

func NewFileStore(dir string, c *crypto.Cipher) *FileStore {
	return &FileStore{dir: dir, cipher: c}
}

func (s *FileStore) file(login string) string {
	return filepath.Join(s.dir, strings.ToLower(filepath.Base(login))+".token")
}

func (s *FileStore) Get(ctx context.Context, login string) (string, error) {
	data, err := os.ReadFile(s.file(login))
	if errors.Is(err, os.ErrNotExist) {
		return "", port.ErrUnauthenticated
	}
	if err != nil {
		return "", err
	}
	plain, err := s.cipher.Decrypt(data)
	return string(plain), err
}

func (s *FileStore) Save(ctx context.Context, login, token string) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	data, err := s.cipher.Encrypt([]byte(token))
	if err != nil {
		return err
	}
	return os.WriteFile(s.file(login), data, 0o600)
}
