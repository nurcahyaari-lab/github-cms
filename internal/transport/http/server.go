// Package httptransport is the HTTP adapter. It turns HTTP requests into service
// calls, and service results into JSON. No business logic lives here.
//
// The package is called httptransport so it never clashes with net/http.
// Another transport (for example gRPC) would live next to it in internal/transport.
package httptransport

import (
	"io/fs"

	"github.com/gorilla/sessions"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// Server holds everything the handlers need. main.go builds it once.
type Server struct {
	AuthService    port.AuthService
	PostService    port.ArticleService
	PageService    port.ArticleService
	ConfigService  port.SiteConfigService
	SiteService    port.SiteService
	ProfileService port.ProfileService
	ProjectService port.ProjectService
	MediaService   port.MediaService
	Verification   port.VerificationService
	StatsService   port.StatsService
	// Renderer makes the Appearance preview and lists the fonts.
	Renderer port.Renderer

	// Sessions keeps the signed in user in a cookie.
	Sessions sessions.Store
	// AdminFiles is the built admin UI (web/admin/dist).
	AdminFiles fs.FS
}
