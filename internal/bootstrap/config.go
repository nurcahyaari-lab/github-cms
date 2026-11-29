package bootstrap

import "time"

// Config is everything the app needs to start. cmd/server reads it from the environment.
type Config struct {
	Port string
	// AllowedUser, when set, is the only GitHub user who can sign in. When empty,
	// any GitHub user can sign in with their username and token. The blog of the
	// signed in user lives in <user>.github.io.
	AllowedUser string
	// SessionKey signs the login cookie; SecretKey encrypts the saved GitHub token.
	SessionKey string
	SecretKey  string
	// DataDir is where the encrypted token is saved.
	DataDir string
	// SecureCookie marks the login cookie https-only.
	SecureCookie bool

	// ShutdownTimeout is how long each part of the app gets to stop.
	ShutdownTimeout time.Duration
	// ShutdownWarnPeriod is how long to wait before stopping, so a load balancer
	// can stop sending new requests first.
	ShutdownWarnPeriod time.Duration
}
