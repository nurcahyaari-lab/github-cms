// Command server runs GitHub CMS. It reads the config, builds the app with
// internal/bootstrap, serves it, and stops it cleanly on SIGINT or SIGTERM.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/nurcahyaari/github-cms/internal/bootstrap"
	"github.com/nurcahyaari/github-cms/pkg/graceful"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	app, err := bootstrap.Build(cfg)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		log.Printf("github cms listening on :%s (repo %s/%s, data %s)", cfg.Port, app.Owner, app.Repo, cfg.DataDir)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	// Waits for SIGINT or SIGTERM, then stops every part at the same time,
	// each within cfg.ShutdownTimeout.
	result := graceful.Shutdown(graceful.Request{
		WarnPeriod:     cfg.ShutdownWarnPeriod,
		ShutdownPeriod: cfg.ShutdownTimeout,
		Operations: map[string]graceful.Operation{
			// Stops taking new requests and waits for the ones in progress,
			// like a publish that is still committing to GitHub.
			"http-server": func(ctx context.Context) error { return server.Shutdown(ctx) },
		},
	})
	if len(result.Errors) > 0 {
		os.Exit(1)
	}
}
