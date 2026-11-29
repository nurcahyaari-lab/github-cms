package httptransport

import (
	"context"
	"net/http"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// loginFromContext returns the GitHub login RequireAuth put in the context.
func loginFromContext(ctx context.Context) string {
	return port.OwnerFrom(ctx)
}

// RequireAuth rejects requests without a signed in user, or when the saved token is
// gone. It puts the user in the context, so every call works on their blog repo.
func (s *Server) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login, _ := s.session(r).Values[sessionKeyLogin].(string)
		if login == "" || !s.AuthService.HasToken(r.Context(), login) {
			response.Error(w, http.StatusUnauthorized, port.ErrUnauthenticated)
			return
		}
		next.ServeHTTP(w, r.WithContext(port.WithOwner(r.Context(), login)))
	})
}
