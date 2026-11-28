package httptransport

import (
	"errors"
	"io/fs"
	"net/http"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// errorStatus maps a service error to an HTTP status.
func errorStatus(err error) int {
	switch {
	case errors.Is(err, port.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, port.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, port.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, port.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, port.ErrUnauthenticated):
		return http.StatusUnauthorized
	}
	return http.StatusInternalServerError
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	response.Json(w, response.SetData(map[string]string{"status": "ok"}))
}

// handleAdminUI serves the admin UI. Unknown paths get index.html,
// so the React router can handle them.
func (s *Server) handleAdminUI(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path[1:]
	if path != "" {
		if _, err := fs.Stat(s.AdminFiles, path); err != nil {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
	}
	http.FileServerFS(s.AdminFiles).ServeHTTP(w, r)
}
