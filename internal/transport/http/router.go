package httptransport

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter registers every endpoint.
//
//   - /healthz and /api/auth/* are public.
//   - Every other /api/* route needs a signed in user.
//   - Every other path serves the admin UI.
func NewRouter(s *Server) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", s.handleHealthz)

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/logout", s.handleLogout)

		r.Group(func(r chi.Router) {
			r.Use(s.RequireAuth)

			r.Get("/me", s.handleMe)

			r.Route("/site", func(r chi.Router) {
				r.Get("/status", s.handleGetSiteStatus)
				r.Post("/provision", s.handleProvisionSite)
				r.Post("/rebuild", s.handleRebuildSite)
				r.Get("/config", s.handleGetSiteConfig)
				r.Get("/config/defaults", s.handleGetDefaultSiteConfig)
				r.Put("/config", s.handleUpdateSiteConfig)
				r.Post("/preview", s.handlePreviewSite)
				r.Get("/fonts", s.handleListFonts)
				r.Get("/share-targets", s.handleListShareTargets)
				r.Get("/verifications", s.handleListVerifications)
				r.Post("/verifications", s.handleUploadVerification)
				r.Delete("/verifications/{name}", s.handleDeleteVerification)
			})

			r.Route("/profile", func(r chi.Router) {
				r.Get("/", s.handleGetProfile)
				r.Put("/", s.handleUpdateProfile)
				r.Post("/import", s.handleImportProfile)
			})

			r.Route("/projects", func(r chi.Router) {
				r.Get("/", s.handleGetProjects)
				r.Put("/", s.handleUpdateProjects)
				r.Post("/import", s.handleImportProjects)
			})

			r.Route("/stats", func(r chi.Router) {
				r.Get("/", s.handleGetStats)
				r.Get("/settings", s.handleGetStatsSettings)
				r.Put("/settings", s.handleUpdateStatsSettings)
			})

			r.Post("/media", s.handleUploadMedia)

			// Posts and pages share the same handlers. See articleService.
			r.Route("/{collection:posts|pages}", func(r chi.Router) {
				r.Get("/", s.handleListArticles)
				r.Post("/", s.handleCreateArticle)
				r.Get("/{slug}", s.handleGetArticle)
				r.Put("/{slug}", s.handleUpdateArticle)
				r.Delete("/{slug}", s.handleDeleteArticle)
			})
		})
	})

	// Uploaded images, at the same URL as on the blog.
	r.With(s.RequireAuth).Get("/uploads/*", s.handleGetUpload)

	r.Get("/*", s.handleAdminUI)
	return r
}
