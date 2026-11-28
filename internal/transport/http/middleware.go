package httptransport

import (
	"context"
	"net/http"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

type loginKey struct{}

// loginFromContext returns the GitHub login RequireAuth put in the context.
func loginFromContext(ctx context.Context) string {
	login, _ := ctx.Value(loginKey{}).(string)
	return login
}

// RequireAuth rejects requests without a signed in user, or when the saved token is gone.
func (s *Server) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login, _ := s.session(r).Values[sessionKeyLogin].(string)
		if login == "" || !s.AuthService.HasToken(r.Context(), login) {
			response.Error(w, http.StatusUnauthorized, port.ErrUnauthenticated)
			return
		}
		ctx := context.WithValue(r.Context(), loginKey{}, login)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
