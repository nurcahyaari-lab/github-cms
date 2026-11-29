package httptransport

import (
	"fmt"
	"net/http"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// handleGetSiteStatus is GET /api/site/status: the repo, Pages URL and last deploy.
func (s *Server) handleGetSiteStatus(w http.ResponseWriter, r *http.Request) {
	st, err := s.SiteService.Status(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(newSiteStatusResponse(st)))
}

// handleProvisionSite is POST /api/site/provision. It creates whatever is
// missing (the <user>.github.io repo, GitHub Pages, the config) and publishes the blog.
func (s *Server) handleProvisionSite(w http.ResponseWriter, r *http.Request) {
	st, err := s.SiteService.Provision(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(newSiteStatusResponse(st)))
}

// handleRebuildSite is POST /api/site/rebuild. It publishes the blog again,
// for example after a CMS update changed the blog design.
func (s *Server) handleRebuildSite(w http.ResponseWriter, r *http.Request) {
	if err := s.SiteService.Rebuild(r.Context()); err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetMessage[any]("blog rebuilt"))
}

// handlePreviewSite is POST /api/site/preview?theme=dark. It renders a sample post
// with the (unsaved) config in the body, and returns the HTML page.
func (s *Server) handlePreviewSite(w http.ResponseWriter, r *http.Request) {
	var req port.SiteConfig
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	page, err := s.Renderer.Preview(req, r.URL.Query().Get("theme"))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

// handleListShareTargets is GET /api/site/share-targets: the share buttons the blog can show.
func (s *Server) handleListShareTargets(w http.ResponseWriter, r *http.Request) {
	response.Json(w, response.SetData(port.ShareTargets))
}

// handleListFonts is GET /api/site/fonts: the fonts the blog can use.
func (s *Server) handleListFonts(w http.ResponseWriter, r *http.Request) {
	response.Json(w, response.SetData(s.Renderer.Fonts()))
}

// handleGetSiteConfig is GET /api/site/config.
func (s *Server) handleGetSiteConfig(w http.ResponseWriter, r *http.Request) {
	c, err := s.ConfigService.Get(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(c))
}

// handleGetDefaultSiteConfig is GET /api/site/config/defaults: the config of a new blog.
func (s *Server) handleGetDefaultSiteConfig(w http.ResponseWriter, r *http.Request) {
	response.Json(w, response.SetData(s.ConfigService.Defaults(r.Context())))
}

// handleUpdateSiteConfig is PUT /api/site/config.
func (s *Server) handleUpdateSiteConfig(w http.ResponseWriter, r *http.Request) {
	var req port.SiteConfig
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	c, err := s.ConfigService.Update(r.Context(), req)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(c))
}
