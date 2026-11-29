package httptransport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gorilla/sessions"

	"github.com/nurcahyaari/github-cms/internal/article"
	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
)

// fakeAuth accepts the token "good" for user "me". hasToken controls RequireAuth.
type fakeAuth struct {
	hasToken bool
}

func (f fakeAuth) Login(ctx context.Context, login, token string) (port.User, error) {
	if token != "good" || login != "me" {
		return port.User{}, port.ErrUnauthenticated
	}
	return port.User{Login: "me"}, nil
}

func (f fakeAuth) HasToken(context.Context, string) bool { return f.hasToken }

type testEnv struct {
	router http.Handler
	cookie *http.Cookie
}

func newTestEnv(t *testing.T, hasToken bool) testEnv {
	t.Helper()
	store := sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	hello := port.Article{Slug: "hello", Title: "Hello", Body: "hi"}
	site := &fake.Publisher{Content: port.Content{Posts: []port.Article{hello}}}
	s := &Server{
		AuthService: fakeAuth{hasToken: hasToken},
		PostService: article.NewService(fake.NewRepo(hello), site, port.PostKind),
		PageService: article.NewService(fake.NewRepo[port.Article](), site, port.PageKind),
		Sessions:    store,
		AdminFiles:  fstest.MapFS{"index.html": {Data: []byte("<html>admin</html>")}},
	}

	// Make a signed in session cookie.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	sess, _ := store.Get(req, sessionName)
	sess.Values[sessionKeyLogin] = "me"
	if err := sess.Save(req, rec); err != nil {
		t.Fatal(err)
	}
	return testEnv{router: NewRouter(s), cookie: rec.Result().Cookies()[0]}
}

func (e testEnv) do(method, path, body string, signedIn bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if signedIn {
		req.AddCookie(e.cookie)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var res struct {
		Data  T      `json:"data"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return res.Data
}

func TestRequiresSignIn(t *testing.T) {
	e := newTestEnv(t, true)
	if rec := e.do(http.MethodGet, "/api/posts", "", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestRequiresSavedToken(t *testing.T) {
	e := newTestEnv(t, false)
	if rec := e.do(http.MethodGet, "/api/posts", "", true); rec.Code != http.StatusUnauthorized {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestLogin(t *testing.T) {
	e := newTestEnv(t, true)

	if rec := e.do(http.MethodPost, "/api/auth/login", `{"login":"me","token":"bad"}`, false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token: code = %d", rec.Code)
	}

	rec := e.do(http.MethodPost, "/api/auth/login", `{"login":"me","token":"good"}`, false)
	if rec.Code != http.StatusOK || len(rec.Result().Cookies()) == 0 {
		t.Fatalf("good token: code = %d, cookies = %v", rec.Code, rec.Result().Cookies())
	}

	// The new cookie signs the user in.
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(rec.Result().Cookies()[0])
	me := httptest.NewRecorder()
	e.router.ServeHTTP(me, req)
	if got := decode[UserResponse](t, me); got.Login != "me" {
		t.Fatalf("me = %+v", got)
	}
}

func TestListPosts(t *testing.T) {
	e := newTestEnv(t, true)
	rec := e.do(http.MethodGet, "/api/posts", "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", rec.Code, rec.Body)
	}
	posts := decode[[]ArticleResponse](t, rec)
	if len(posts) != 1 || posts[0].Slug != "hello" || posts[0].Body != "" {
		t.Fatalf("posts = %+v", posts)
	}
}

func TestCreatePage(t *testing.T) {
	e := newTestEnv(t, true)

	rec := e.do(http.MethodPost, "/api/pages", `{"title":"About me","body":"Hi"}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: code = %d, body = %s", rec.Code, rec.Body)
	}
	if got := decode[ArticleResponse](t, rec); got.Slug != "about-me" || got.Body != "Hi" {
		t.Fatalf("got %+v", got)
	}
}

func TestErrorStatus(t *testing.T) {
	e := newTestEnv(t, true)
	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/posts/missing", "", http.StatusNotFound},
		{http.MethodPost, "/api/posts", `{"title":""}`, http.StatusBadRequest},
		{http.MethodPost, "/api/posts", `{"title":"Hello"}`, http.StatusConflict},
		{http.MethodPost, "/api/posts", `not json`, http.StatusBadRequest},
	}
	for _, c := range cases {
		if rec := e.do(c.method, c.path, c.body, true); rec.Code != c.want {
			t.Errorf("%s %s: code = %d, want %d", c.method, c.path, rec.Code, c.want)
		}
	}
}

func TestAdminUIFallback(t *testing.T) {
	e := newTestEnv(t, true)
	rec := e.do(http.MethodGet, "/posts/hello", "", false)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "admin") {
		t.Fatalf("code = %d, body = %s", rec.Code, rec.Body)
	}
}
