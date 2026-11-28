package httptransport

import (
	"fmt"
	"net/http"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// The project list is sent as is: its JSON is also the content/projects.json file format.

// handleGetProjects is GET /api/projects.
func (s *Server) handleGetProjects(w http.ResponseWriter, r *http.Request) {
	l, err := s.ProjectService.Get(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(l))
}

// handleUpdateProjects is PUT /api/projects. It saves the list and rebuilds the Projects page.
func (s *Server) handleUpdateProjects(w http.ResponseWriter, r *http.Request) {
	var req port.ProjectList
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	l, err := s.ProjectService.Update(r.Context(), req)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(l))
}

// handleImportProjects is POST /api/projects/import. It adds your pinned GitHub repos
// to the list, without saving it.
func (s *Server) handleImportProjects(w http.ResponseWriter, r *http.Request) {
	l, err := s.ProjectService.ImportFromGitHub(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(l))
}
