package httptransport

import (
	"fmt"
	"net/http"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// The profile is sent as is: its JSON is also the content/profile.json file format.

// handleGetProfile is GET /api/profile.
func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.ProfileService.Get(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(p))
}

// handleUpdateProfile is PUT /api/profile. It saves the profile and rebuilds the About page.
func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	var req port.Profile
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	p, err := s.ProfileService.Update(r.Context(), req)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(p))
}

// handleImportProfile is POST /api/profile/import. It returns the profile filled
// from the GitHub account, without saving it.
func (s *Server) handleImportProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.ProfileService.ImportFromGitHub(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(p))
}
