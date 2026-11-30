package goatcounter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New()
	c.base = func(code string) string { return srv.URL + "/" + code }
	return c
}

func TestHits(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/stats/hits" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("request %s %v", r.URL, r.Header)
		}
		if q := r.URL.Query(); q.Get("start") != "2026-11-01T10:00:00Z" || q.Get("limit") != "100" {
			t.Errorf("query %v", q)
		}
		w.Write([]byte(`{"hits":[{"path":"/posts/a","title":"A","count":7},{"path":"click","count":3,"event":true}],"more":false}`))
	})
	start := time.Date(2026, 11, 1, 10, 42, 0, 0, time.UTC)
	hits, err := c.Hits(context.Background(), "me", "k", start, start.Add(time.Hour))
	if err != nil || len(hits) != 1 || hits[0] != (port.PageHits{Path: "/posts/a", Title: "A", Visitors: 7}) {
		t.Fatalf("hits = %+v, err = %v", hits, err)
	}
}

func TestBadKey(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	_, err := c.Total(context.Background(), "me", "bad", time.Now(), time.Now())
	// Not ErrUnauthenticated, which would sign the user out of the admin.
	if !errors.Is(err, port.ErrInvalid) || errors.Is(err, port.ErrUnauthenticated) {
		t.Fatalf("err = %v", err)
	}
}
