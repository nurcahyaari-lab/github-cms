package github

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// newTestClient points a client at a fake GitHub API.
func newTestClient(t *testing.T, routes map[string]http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing token on %s %s", r.Method, r.URL.Path)
		}
		h, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	c := New(staticToken("tok"), "me", "me.github.io")
	c.base = srv.URL
	return c
}

func reply(v any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode(v) }
}

func TestCommit(t *testing.T) {
	var tree map[string]any
	var newRef map[string]string
	var blob map[string]string

	c := newTestClient(t, map[string]http.HandlerFunc{
		"GET /repos/me/me.github.io":                     reply(map[string]string{"default_branch": "main"}),
		"GET /repos/me/me.github.io/git/refs/heads/main": reply(map[string]any{"object": map[string]string{"sha": "head"}}),
		"GET /repos/me/me.github.io/git/commits/head":    reply(map[string]any{"tree": map[string]string{"sha": "base"}}),
		"POST /repos/me/me.github.io/git/trees": func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&tree)
			reply(map[string]string{"sha": "tree1"})(w, r)
		},
		"POST /repos/me/me.github.io/git/commits": reply(map[string]string{"sha": "commit1"}),
		"POST /repos/me/me.github.io/git/blobs": func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&blob)
			reply(map[string]string{"sha": "blob1"})(w, r)
		},
		"PATCH /repos/me/me.github.io/git/refs/heads/main": func(w http.ResponseWriter, r *http.Request) {
			json.NewDecoder(r.Body).Decode(&newRef)
			reply(map[string]string{})(w, r)
		},
	})

	err := c.Commit(context.Background(), "msg", []port.File{
		{Path: "a.md", Content: []byte("hi")},
		{Path: "old.md", Delete: true},
		{Path: "icon.png", Content: []byte{0x89, 'P', 'N', 'G', 0xff, 0xfe}},
		{Path: ".nojekyll", Content: []byte{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if tree["base_tree"] != "base" {
		t.Fatalf("tree = %v", tree)
	}
	entries := tree["tree"].([]any)
	text := entries[0].(map[string]any)
	if _, hasSHA := text["sha"]; text["content"] != "hi" || hasSHA {
		t.Fatalf("text entry must send content and no sha, got %v", text)
	}
	if sha, ok := entries[1].(map[string]any)["sha"]; !ok || sha != nil {
		t.Fatalf("delete entry must send sha: null, got %v", entries[1])
	}
	empty := entries[3].(map[string]any)
	if content, ok := empty["content"]; !ok || content != "" {
		t.Fatalf(`empty file must send "content": "", got %v`, empty)
	}
	binary := entries[2].(map[string]any)
	if _, hasContent := binary["content"]; binary["sha"] != "blob1" || hasContent || blob["encoding"] != "base64" {
		t.Fatalf("binary entry must point at the uploaded blob, got %v (blob request %v)", binary, blob)
	}
	if newRef["sha"] != "commit1" {
		t.Fatalf("ref = %v", newRef)
	}
}

func TestDir(t *testing.T) {
	c := newTestClient(t, map[string]http.HandlerFunc{
		"POST /graphql": func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			var req struct {
				Variables map[string]string `json:"variables"`
			}
			json.Unmarshal(body, &req)
			if req.Variables["expr"] != "HEAD:content/posts" {
				t.Errorf("expr = %s", req.Variables["expr"])
			}
			w.Write([]byte(`{"data":{"repository":{"object":{"entries":[
				{"name":"a.md","type":"blob","object":{"text":"A"}},
				{"name":"img","type":"tree","object":{}}
			]}}}}`))
		},
	})

	files, err := c.Dir(context.Background(), "content/posts")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != "content/posts/a.md" || string(files[0].Content) != "A" {
		t.Fatalf("files = %+v", files)
	}
}

func TestNotFound(t *testing.T) {
	c := newTestClient(t, nil)
	if _, err := c.File(context.Background(), "content/config.json"); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}
