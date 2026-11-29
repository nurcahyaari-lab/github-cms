package site

import (
	"context"
	"encoding/json"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nurcahyaari/github-cms/internal/article"
	"github.com/nurcahyaari/github-cms/internal/github"
	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/codec"
)

// fakeGitHub keeps files in memory. Missing things return ErrNotFound.
type fakeGitHub struct {
	port.GitHub
	repo    bool
	pages   *port.Pages
	files   map[string][]byte
	commits [][]port.File
	dirs    []string // every dir listed, to check what a publish reads
}

func (f *fakeGitHub) Repo(context.Context) (port.Repo, error) {
	if !f.repo {
		return port.Repo{}, port.ErrNotFound
	}
	return port.Repo{Name: "me.github.io", DefaultBranch: "main"}, nil
}

func (f *fakeGitHub) CreateRepo(ctx context.Context) (port.Repo, error) {
	f.repo = true
	return f.Repo(ctx)
}

func (f *fakeGitHub) Pages(context.Context) (port.Pages, error) {
	if f.pages == nil {
		return port.Pages{}, port.ErrNotFound
	}
	return *f.pages, nil
}

func (f *fakeGitHub) EnablePages(ctx context.Context, branch string) (port.Pages, error) {
	f.pages = &port.Pages{BuildType: "legacy", Branch: branch, Path: "/"}
	return *f.pages, nil
}

func (f *fakeGitHub) UpdatePages(ctx context.Context, branch string) error {
	_, err := f.EnablePages(ctx, branch)
	return err
}

func (f *fakeGitHub) File(ctx context.Context, p string) ([]byte, error) {
	b, ok := f.files[p]
	if !ok {
		return nil, port.ErrNotFound
	}
	return b, nil
}

func (f *fakeGitHub) Dir(ctx context.Context, dir string) ([]port.File, error) {
	f.dirs = append(f.dirs, dir)
	var out []port.File
	for p, b := range f.files {
		d := path.Dir(p)
		if d == "." {
			d = ""
		}
		if d == dir {
			out = append(out, port.File{Path: p, Content: b})
		}
	}
	slices.SortFunc(out, func(a, b port.File) int { return strings.Compare(a.Path, b.Path) })
	return out, nil
}

func (f *fakeGitHub) Commit(ctx context.Context, _ string, files []port.File) error {
	f.commits = append(f.commits, files)
	for _, file := range files {
		if file.Delete {
			delete(f.files, file.Path)
		} else {
			f.files[file.Path] = file.Content
		}
	}
	return nil
}

func (f *fakeGitHub) LatestRun(context.Context) (port.Run, error) {
	return port.Run{}, port.ErrNotFound
}

// fakeRenderer builds index.html plus one file per published post, with the body
// as content. It records what a partial render was asked for.
type fakeRenderer struct {
	port.Renderer
	full  int
	slugs []string
	tags  []string
}

func (r *fakeRenderer) Render(c port.Content) ([]port.File, error) {
	r.full++
	files := []port.File{{Path: "index.html"}}
	for _, p := range port.Published(c.Posts) {
		files = append(files, port.File{Path: "posts/" + p.Slug + ".html", Content: []byte(p.Body)})
	}
	return files, nil
}

func (r *fakeRenderer) RenderPosts(c port.Content, slugs, tags []string) ([]port.File, error) {
	r.slugs, r.tags = slugs, tags
	files := []port.File{{Path: "index.html"}}
	for _, s := range slugs {
		p, ok := find(port.Published(c.Posts), s)
		if !ok {
			files = append(files, port.File{Path: "posts/" + s + ".html", Delete: true})
			continue
		}
		files = append(files, port.File{Path: "posts/" + s + ".html", Content: []byte(p.Body)})
	}
	return files, nil
}

func (r *fakeRenderer) RenderPage(c port.Content, slug string) ([]port.File, error) {
	if a, ok := c.FindArticle(port.PageKind, slug); ok {
		return []port.File{{Path: slug + ".html", Content: []byte(a.Body)}}, nil
	}
	return nil, nil
}

// newService stores everything as files in gh, like the real app.
func newService(gh *fakeGitHub) (*Service, *fakeRenderer) {
	r := &fakeRenderer{}
	return NewService(Deps{
		GitHub:   gh,
		Posts:    github.NewStore(gh, article.Codec{}, "content/posts", ".md"),
		Pages:    github.NewStore(gh, article.Codec{}, "content/pages", ".md"),
		Index:    github.NewStore(gh, codec.JSON[port.Index]{}, "content", ".json"),
		Config:   github.NewStore(gh, codec.JSON[port.SiteConfig]{}, "content", ".json"),
		Profile:  github.NewStore(gh, codec.JSON[port.Profile]{}, "content", ".json"),
		Projects: github.NewStore(gh, codec.JSON[port.ProjectList]{}, "content", ".json"),
		Renderer: r,
		Fallback: func(context.Context) port.SiteConfig { return port.SiteConfig{Title: "Blog"} },
	}), r
}

// seed writes the posts to the repo.
func seed(t *testing.T, gh *fakeGitHub, posts ...port.Article) {
	t.Helper()
	for _, p := range posts {
		data, err := article.Codec{}.Encode(p)
		if err != nil {
			t.Fatal(err)
		}
		gh.files["content/posts/"+p.Slug+".md"] = data
	}
}

func newRepo() *fakeGitHub { return &fakeGitHub{repo: true, files: map[string][]byte{}} }

func day(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }

// published sets up a repo with posts a (oldest), b and c (newest), built once.
func published(t *testing.T) (*fakeGitHub, *Service, *fakeRenderer) {
	t.Helper()
	gh := newRepo()
	seed(t, gh,
		port.Article{Slug: "a", Title: "A", Date: day(1), Tags: []string{"go"}, Body: "body a"},
		port.Article{Slug: "b", Title: "B", Date: day(2), Body: "body b"},
		port.Article{Slug: "c", Title: "C", Date: day(3), Body: "body c"},
	)
	s, r := newService(gh)
	if err := s.Rebuild(context.Background()); err != nil {
		t.Fatal(err)
	}
	gh.dirs, r.full = nil, 0
	return gh, s, r
}

func manifestOf(t *testing.T, gh *fakeGitHub) []string {
	t.Helper()
	var m []string
	if err := json.Unmarshal(gh.files[manifestPath], &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func putPost(s *Service, a port.Article) error {
	data, _ := article.Codec{}.Encode(a)
	return s.PublishArticle(context.Background(), "Save", port.ArticleChange{
		Kind: port.PostKind, Slug: a.Slug, Article: &a,
		File: port.File{Path: "content/posts/" + a.Slug + ".md", Content: data},
	})
}

func TestPublishArticleReadsOnlyTheIndex(t *testing.T) {
	gh, s, r := published(t)

	// d is the newest post, so c (the one after it) gets a "newer" link.
	if err := putPost(s, port.Article{Slug: "d", Title: "D", Date: day(4), Tags: []string{"new"}, Body: "body d"}); err != nil {
		t.Fatal(err)
	}
	if r.full != 0 || len(gh.dirs) != 0 {
		t.Fatalf("full renders = %d, dirs listed = %v: a post save must not read every article", r.full, gh.dirs)
	}
	if strings.Join(r.slugs, ",") != "d,c" || strings.Join(r.tags, ",") != "new" {
		t.Fatalf("rendered slugs %v, tags %v", r.slugs, r.tags)
	}
	got := paths(gh.commits[len(gh.commits)-1])
	for _, want := range []string{"content/posts/d.md", "content/index.json", "index.html", "posts/d.html", "posts/c.html", manifestPath} {
		if !slices.Contains(got, want) {
			t.Fatalf("commit %v is missing %s", got, want)
		}
	}
	if strings.TrimSpace(string(gh.files["posts/c.html"])) != "body c" {
		t.Fatal("the neighbor page was rendered without its body")
	}

	idx, err := s.Index(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Posts) != 4 || idx.Posts[0].Slug != "d" || idx.Posts[0].Body != "" {
		t.Fatalf("index = %+v", idx.Posts)
	}
	if !slices.Contains(manifestOf(t, gh), "posts/d.html") {
		t.Fatal("manifest is missing the new page")
	}
}

func TestPublishArticleDelete(t *testing.T) {
	gh, s, r := published(t)

	err := s.PublishArticle(context.Background(), "Delete", port.ArticleChange{
		Kind: port.PostKind, Slug: "b", File: port.File{Path: "content/posts/b.md", Delete: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	// a and c linked to b; now they link to each other.
	if strings.Join(r.slugs, ",") != "b,a,c" {
		t.Fatalf("rendered %v", r.slugs)
	}
	if _, ok := gh.files["posts/b.html"]; ok {
		t.Fatal("posts/b.html was not deleted")
	}
	if slices.Contains(manifestOf(t, gh), "posts/b.html") {
		t.Fatal("the manifest still lists the deleted page")
	}
}

func TestPublishArticleDraftBuildsNothing(t *testing.T) {
	gh, s, r := published(t)
	if err := putPost(s, port.Article{Slug: "wip", Title: "WIP", Draft: true, Body: "x"}); err != nil {
		t.Fatal(err)
	}
	got := paths(gh.commits[len(gh.commits)-1])
	if r.slugs != nil || slices.Contains(got, "index.html") {
		t.Fatalf("a draft must not change the blog, commit = %v", got)
	}
	if !slices.Contains(got, "content/posts/wip.md") || !slices.Contains(got, "content/index.json") {
		t.Fatalf("commit = %v", got)
	}
}

func TestPublishArticleWithoutIndexRebuildsAll(t *testing.T) {
	gh := newRepo()
	seed(t, gh, port.Article{Slug: "a", Title: "A", Date: day(1)})
	s, r := newService(gh)

	if err := putPost(s, port.Article{Slug: "b", Title: "B", Date: day(2)}); err != nil {
		t.Fatal(err)
	}
	if r.full != 1 {
		t.Fatal("the first save of an old repo must rebuild everything")
	}
	idx, _ := s.index.Get(context.Background(), port.IndexKey)
	if len(idx.Posts) != 2 {
		t.Fatalf("the rebuild must write the index, got %+v", idx)
	}
}

func TestPageMenuChangeRebuildsAll(t *testing.T) {
	gh, s, r := published(t)
	ctx := context.Background()
	gh.files["content/config.json"] = []byte(`{"pages":["uses"]}`)
	page := func(title string) port.ArticleChange {
		a := port.Article{Slug: "uses", Title: title}
		return port.ArticleChange{Kind: port.PageKind, Slug: "uses", Article: &a, File: port.File{Path: "content/pages/uses.md"}}
	}

	// A new page in the menu adds a menu item on every page.
	if err := s.PublishArticle(ctx, "Add", page("Uses")); err != nil {
		t.Fatal(err)
	}
	if r.full != 1 {
		t.Fatal("adding a menu page must rebuild everything")
	}
	gh.files["content/pages/uses.md"] = []byte("---\ntitle: Uses\n---\n")

	// Same title: only the page itself.
	if err := s.PublishArticle(ctx, "Update", page("Uses")); err != nil {
		t.Fatal(err)
	}
	if r.full != 1 || !slices.Contains(paths(gh.commits[len(gh.commits)-1]), "uses.html") {
		t.Fatalf("an edit that keeps the title must build only the page, commit = %v", paths(gh.commits[len(gh.commits)-1]))
	}

	// New title: the menu changes.
	if err := s.PublishArticle(ctx, "Update", page("Tools")); err != nil {
		t.Fatal(err)
	}
	if r.full != 2 {
		t.Fatal("renaming a menu page must rebuild everything")
	}
}

func paths(files []port.File) []string {
	var out []string
	for _, f := range files {
		out = append(out, f.Path)
	}
	return out
}

func TestProvisionNewRepo(t *testing.T) {
	gh := &fakeGitHub{files: map[string][]byte{}}
	s, _ := newService(gh)
	if _, err := s.Provision(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !gh.repo || gh.pages == nil || gh.pages.Branch != "main" {
		t.Fatalf("repo = %v, pages = %+v", gh.repo, gh.pages)
	}
	got := paths(gh.commits[0])
	for _, want := range []string{"content/config.json", "content/index.json", "index.html", manifestPath} {
		if !slices.Contains(got, want) {
			t.Fatalf("commit %v is missing %s", got, want)
		}
	}
}

func TestProvisionFixesActionsPages(t *testing.T) {
	gh := &fakeGitHub{repo: true, pages: &port.Pages{BuildType: "workflow"}, files: map[string][]byte{}}
	s, _ := newService(gh)
	if _, err := s.Provision(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gh.pages.BuildType != "legacy" || gh.pages.Path != "/" {
		t.Fatalf("pages = %+v", gh.pages)
	}
}

func TestPublishRemovesStaleFiles(t *testing.T) {
	gh := newRepo()
	ctx := context.Background()

	seed(t, gh, port.Article{Slug: "a"}, port.Article{Slug: "b"})
	s, _ := newService(gh)
	if err := s.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}

	// Post b is deleted; its HTML must go. A file the CMS didn't build must stay.
	gh.files["posts/mine.html"] = []byte("not from the cms")
	delete(gh.files, "content/posts/b.md")
	if err := s.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}

	if _, ok := gh.files["posts/b.html"]; ok {
		t.Fatal("stale posts/b.html was not deleted")
	}
	if _, ok := gh.files["posts/mine.html"]; !ok {
		t.Fatal("a file the CMS didn't build was deleted")
	}
	var manifest []string
	json.Unmarshal(gh.files[manifestPath], &manifest)
	if strings.Join(manifest, ",") != "index.html,posts/a.html" {
		t.Fatalf("manifest = %v", manifest)
	}
}
