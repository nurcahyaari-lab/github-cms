package port

import "context"

type User struct {
	Login     string
	Name      string
	AvatarURL string
	// Public profile fields, used to fill the About page.
	Bio      string
	Location string
	Company  string
	Blog     string
	Twitter  string
	URL      string
}

type AuthService interface {
	// Login checks that the personal access token belongs to the GitHub user login,
	// saves it and returns its user.
	Login(ctx context.Context, login, token string) (User, error)
	HasToken(ctx context.Context, login string) bool
}

// TokenStore keeps the GitHub personal access token of a user.
type TokenStore interface {
	Get(ctx context.Context, login string) (string, error)
	Save(ctx context.Context, login, token string) error
}

// TokenSource gives the token to call GitHub with. It is read on every call, so a
// new sign in takes effect without a restart.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}
