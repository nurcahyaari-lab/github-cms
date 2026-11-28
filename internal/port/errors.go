package port

import "errors"

// Errors shared by every layer. Wrap them with fmt.Errorf("%w: ...") to add detail.
var (
	ErrNotFound  = errors.New("not found")
	ErrInvalid   = errors.New("invalid input")
	ErrConflict  = errors.New("already exists")
	ErrForbidden = errors.New("forbidden")
	// ErrUnauthenticated means the GitHub token is missing, expired or revoked.
	ErrUnauthenticated = errors.New("github token is missing or invalid")
)
