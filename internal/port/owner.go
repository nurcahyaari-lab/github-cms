package port

import (
	"context"
	"strings"
)

type ownerKey struct{}

// WithOwner returns a context for the signed in GitHub user. The blog of that
// user (<owner>.github.io) is the repo every call in the context works on.
func WithOwner(ctx context.Context, login string) context.Context {
	return context.WithValue(ctx, ownerKey{}, login)
}

// OwnerFrom returns the GitHub user WithOwner put in the context, or "".
func OwnerFrom(ctx context.Context) string {
	login, _ := ctx.Value(ownerKey{}).(string)
	return login
}

// BlogRepo is the GitHub Pages repo of owner.
func BlogRepo(owner string) string {
	return strings.ToLower(owner) + ".github.io"
}

// ConfigDefaults gives the config of a new blog for the user in the context.
type ConfigDefaults func(ctx context.Context) SiteConfig
