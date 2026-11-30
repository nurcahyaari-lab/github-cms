// Package bootstrap builds the app: it creates every adapter and service and
// connects them. cmd/server only reads the config, calls Build, and runs the server.
package bootstrap

import (
	"crypto/sha256"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gorilla/sessions"

	"github.com/nurcahyaari/github-cms/internal/article"
	"github.com/nurcahyaari/github-cms/internal/auth"
	"github.com/nurcahyaari/github-cms/internal/blog"
	"github.com/nurcahyaari/github-cms/internal/github"
	"github.com/nurcahyaari/github-cms/internal/goatcounter"
	"github.com/nurcahyaari/github-cms/internal/media"
	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/internal/profile"
	"github.com/nurcahyaari/github-cms/internal/project"
	"github.com/nurcahyaari/github-cms/internal/site"
	"github.com/nurcahyaari/github-cms/internal/siteconfig"
	"github.com/nurcahyaari/github-cms/internal/stats"
	"github.com/nurcahyaari/github-cms/internal/token"
	httptransport "github.com/nurcahyaari/github-cms/internal/transport/http"
	"github.com/nurcahyaari/github-cms/internal/verification"
	"github.com/nurcahyaari/github-cms/pkg/codec"
	"github.com/nurcahyaari/github-cms/pkg/crypto"
	"github.com/nurcahyaari/github-cms/web"
)

// App is the built app, ready to serve.
type App struct {
	// Handler serves the admin UI and the API.
	Handler http.Handler
}

// Build creates and connects every part of the app.
func Build(cfg Config) (*App, error) {
	cipher, err := crypto.New(cfg.SecretKey)
	if err != nil {
		return nil, err
	}
	tokens := token.NewFileStore(filepath.Join(cfg.DataDir, "tokens"), cipher)

	// The signed in user comes from the session on each request, so one GitHub
	// client works on the <user>.github.io repo of whoever is signed in.
	gh := github.New(token.NewUserSource(tokens), "", "")
	// Sign in checks a new token with its own client, before the token is saved.
	ghFactory := github.NewFactory()

	renderer, err := blog.New()
	if err != nil {
		return nil, err
	}

	// Storage: each kind of content is files in the repo.
	postStore := github.NewStore(gh, article.Codec{}, "content/posts", ".md")
	pageStore := github.NewStore(gh, article.Codec{}, "content/pages", ".md")
	indexStore := github.NewStore(gh, codec.JSON[port.Index]{}, "content", ".json")
	configStore := github.NewStore(gh, codec.JSON[port.SiteConfig]{}, "content", ".json")
	profileStore := github.NewStore(gh, codec.JSON[port.Profile]{}, "content", ".json")
	projectStore := github.NewStore(gh, codec.JSON[port.ProjectList]{}, "content", ".json")
	defaults := port.ConfigDefaults(siteconfig.DefaultForOwner)

	siteService := site.NewService(site.Deps{
		GitHub:   gh,
		Posts:    postStore,
		Pages:    pageStore,
		Index:    indexStore,
		Config:   configStore,
		Profile:  profileStore,
		Projects: projectStore,
		Renderer: renderer,
		Fallback: defaults,
	})

	configService := siteconfig.NewService(configStore, siteService, gh, defaults)
	// The GoatCounter API key is a secret too, so it is kept like the GitHub token.
	statsKeys := token.NewFileStore(filepath.Join(cfg.DataDir, "goatcounter"), cipher)

	router := httptransport.NewRouter(&httptransport.Server{
		AuthService:    auth.NewService(cfg.AllowedUser, tokens, ghFactory),
		PostService:    article.NewService(postStore, siteService, port.PostKind),
		PageService:    article.NewService(pageStore, siteService, port.PageKind),
		ConfigService:  configService,
		SiteService:    siteService,
		ProfileService: profile.NewService(profileStore, siteService, gh),
		ProjectService: project.NewService(projectStore, siteService, gh),
		MediaService:   media.NewService(gh),
		Verification:   verification.NewService(gh),
		StatsService:   stats.NewService(configService, siteService, statsKeys, goatcounter.New()),
		Renderer:       renderer,
		Sessions:       newSessionStore(cfg),
		AdminFiles:     web.Admin(),
	})

	return &App{Handler: router}, nil
}

// newSessionStore keeps the signed in user in a signed, encrypted cookie for 30 days.
func newSessionStore(cfg Config) *sessions.CookieStore {
	store := sessions.NewCookieStore(deriveKey(cfg.SessionKey, "hash"), deriveKey(cfg.SessionKey, "block"))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   cfg.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	}
	return store
}

// deriveKey turns a secret into a 32 byte key for one purpose.
func deriveKey(secret, purpose string) []byte {
	k := sha256.Sum256([]byte(purpose + ":" + secret))
	return k[:]
}
