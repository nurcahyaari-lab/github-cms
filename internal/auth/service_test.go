package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// fakeGitHub knows one valid token, "good", which belongs to login.
type fakeGitHub struct {
	port.GitHub
	token string
	login string
}

func (f fakeGitHub) User(context.Context) (port.User, error) {
	if f.token != "good" {
		return port.User{}, port.ErrUnauthenticated
	}
	return port.User{Login: f.login}, nil
}

type memTokens map[string]string

func (m memTokens) Get(ctx context.Context, login string) (string, error) {
	t, ok := m[login]
	if !ok {
		return "", port.ErrUnauthenticated
	}
	return t, nil
}

func (m memTokens) Save(ctx context.Context, login, token string) error {
	m[login] = token
	return nil
}

// fakeFactory makes fakeGitHub clients whose valid token belongs to login.
type fakeFactory struct{ login string }

func (f fakeFactory) ForToken(t string) port.GitHub { return fakeGitHub{token: t, login: f.login} }

// newService makes a service whose valid token belongs to owner.
func newService(allowed, owner string, tokens memTokens) *Service {
	return NewService(allowed, tokens, fakeFactory{login: owner})
}

func TestLogin(t *testing.T) {
	for _, allowed := range []string{"", "me"} {
		tokens := memTokens{}
		u, err := newService(allowed, "Me", tokens).Login(context.Background(), " @me ", " good ")
		if err != nil || u.Login != "Me" {
			t.Fatalf("allowed %q: u = %+v, err = %v", allowed, u, err)
		}
		if tokens["Me"] != "good" {
			t.Fatalf("allowed %q: token not saved: %v", allowed, tokens)
		}
	}
}

func TestLoginErrors(t *testing.T) {
	ctx := context.Background()
	cases := map[string]struct {
		allowed, owner, login, token string
		want                         error
	}{
		"no username":    {"", "me", "", "good", port.ErrInvalid},
		"no token":       {"", "me", "me", "", port.ErrInvalid},
		"bad token":      {"", "me", "me", "bad", port.ErrUnauthenticated},
		"someone else's": {"", "someone", "me", "good", port.ErrForbidden},
		"not allowed":    {"me", "someone", "someone", "good", port.ErrForbidden},
	}
	for name, c := range cases {
		tokens := memTokens{}
		if _, err := newService(c.allowed, c.owner, tokens).Login(ctx, c.login, c.token); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
		if len(tokens) != 0 {
			t.Errorf("%s: token saved", name)
		}
	}
}
