package bootstrap

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBuild(t *testing.T) {
	app, err := Build(Config{AllowedUser: "Me", SessionKey: "s", SecretKey: "k", DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if app.Repo != "me.github.io" {
		t.Fatalf("repo = %s", app.Repo)
	}

	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/posts", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("api without sign in = %d", rec.Code)
	}
}

func TestBuildNeedsASecretKey(t *testing.T) {
	if _, err := Build(Config{AllowedUser: "me", SessionKey: "s", DataDir: t.TempDir()}); err == nil {
		t.Fatal("want an error without SECRET_KEY")
	}
}
