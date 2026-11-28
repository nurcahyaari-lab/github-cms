package blog

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

func testContent() port.Content {
	return port.Content{
		Config: port.SiteConfig{
			Title: "My Blog", URL: "https://me.github.io", Layout: "grid", Share: port.DefaultShare, Pages: []string{"archive", "tags", "about", "projects"},
			Fonts: port.Fonts{Body: "Inter", Heading: "Inter", Mono: "JetBrains Mono"},
			Theme: port.Theme{Dark: port.Palette{Accent: "#00add8", Background: "red;}"}},
		},
		Posts: []port.Article{
			{Slug: "first", Title: "First", Tags: []string{"Go"}, Date: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				Body: "## Intro\n\nHello `x`.\n\n```go\nfunc main() {}\n```\n\n### Details\n\nMore.\n\n## End\n"},
			{Slug: "second", Title: "Second <b>", Date: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Body: "Hi"},
			{Slug: "draft", Title: "Draft", Draft: true, Body: "secret"},
		},
		Pages: []port.Article{{Slug: "about", Title: "Old about page", Body: "old"}, {Slug: "hidden", Title: "Hidden", Body: "x"}},
		Projects: port.ProjectList{Projects: []port.Project{
			{Name: "kite", Description: "Code generator", Stack: []string{"Go"}},
			{Name: "golang-starter", Stars: 304, Featured: true, Repo: "https://github.com/me/golang-starter"},
		}},
		Profile: port.Profile{Name: "Ari", Headline: "Backend engineer", Bio: "I like **Go**.", Experience: []port.Experience{{Role: "Engineer", Company: "Acme", Period: "2022 – now"}}},
	}
}

func TestRenderHomeIntro(t *testing.T) {
	home := render(t)["index.html"]
	for _, want := range []string{"~/ari", "ari@blog", "whoami", "Backend engineer"} {
		if !strings.Contains(home, want) {
			t.Errorf("home is missing %q", want)
		}
	}
}

func TestShareLinks(t *testing.T) {
	p := postView{URL: "/posts/a", Title: "Go & you"}

	// Only chosen destinations, in the fixed order; native and copy are buttons, not links.
	links := p.ShareLinks("https://me.github.io", []string{"email", "native", "x"})
	if len(links) != 2 || links[0].Label != "x" || links[1].Label != "email" {
		t.Fatalf("links = %+v", links)
	}
	want := "https://x.com/intent/post?text=Go+%26+you&url=https%3A%2F%2Fme.github.io%2Fposts%2Fa"
	if links[0].URL != want {
		t.Fatalf("x link = %s, want %s", links[0].URL, want)
	}
	if links[1].URL != "mailto:?body=https%3A%2F%2Fme.github.io%2Fposts%2Fa&subject=Go+%26+you" {
		t.Fatalf("email link = %s", links[1].URL)
	}
	if p.ShareLinks("", []string{"x"}) != nil {
		t.Fatal("no site URL must mean no share links")
	}
}

func TestEveryShareTargetWorks(t *testing.T) {
	ids := make([]string, len(port.ShareTargets))
	for i, target := range port.ShareTargets {
		ids[i] = target.ID
	}
	links := postView{URL: "/posts/a", Title: "A"}.ShareLinks("https://me.github.io", ids)
	if len(links) != len(port.ShareTargets)-2 { // minus the native and copy buttons
		t.Fatalf("got %d links for %d targets: every link target needs a URL builder", len(links), len(port.ShareTargets))
	}
}

func TestRenderShareAndPreviewTags(t *testing.T) {
	post := render(t)["posts/first.html"]
	for _, want := range []string{
		`<link rel="canonical" href="https://me.github.io/posts/first">`,
		`<meta property="og:title" content="First">`,
		`<meta property="og:type" content="article">`,
		`data-share-url="https://me.github.io/posts/first"`,
		`www.linkedin.com/sharing/share-offsite`,
	} {
		if !strings.Contains(post, want) {
			t.Errorf("post is missing %q", want)
		}
	}
}

func TestRenderWithoutShare(t *testing.T) {
	r, _ := New()
	c := testContent()
	c.Config.Share = []string{}
	files, err := r.Render(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Path == "posts/first.html" && strings.Contains(string(f.Content), `class="share"`) {
			t.Fatal("no share destinations must hide the share block")
		}
	}
}

func TestRenderTagsOnHome(t *testing.T) {
	out := render(t)
	home := out["index.html"]
	if !strings.Contains(home, "ls tags/") || !strings.Contains(home, `href="/tags/go"`) {
		t.Error("home must list the tags")
	}
	if !strings.Contains(out["tags/go.html"], "First") {
		t.Error("the tag page must list its posts")
	}
}

func TestRenderProjects(t *testing.T) {
	out := render(t)
	page := out["projects.html"]
	starter, kite := strings.Index(page, "golang-starter"), strings.Index(page, "kite")
	if starter < 0 || kite < 0 || starter > kite {
		t.Fatal("featured project must come first")
	}
	if !strings.Contains(page, "★ 304") || !strings.Contains(out["index.html"], `href="/projects"`) {
		t.Error("stars or menu link missing")
	}
}

func TestRenderAbout(t *testing.T) {
	about := render(t)["about.html"]
	for _, want := range []string{"Ari", "Backend engineer", "<strong>Go</strong>", "Acme", "2022 – now"} {
		if !strings.Contains(about, want) {
			t.Errorf("about is missing %q", want)
		}
	}
	if strings.Contains(about, "Old about page") {
		t.Error("the old about page replaced the profile")
	}
}

func render(t *testing.T) map[string]string {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	files, err := r.Render(testContent())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Path] = string(f.Content)
	}
	return out
}

func TestRenderFiles(t *testing.T) {
	out := render(t)
	for _, want := range []string{
		"index.html", "posts/first.html", "posts/second.html", "about.html", "archive.html",
		"tags.html", "tags/go.html", "404.html", "assets/style.css", "assets/blog.js", ".nojekyll",
		"favicon.svg", "favicon.ico", "apple-touch-icon.png",
	} {
		if _, ok := out[want]; !ok {
			t.Errorf("missing %s", want)
		}
	}
	for _, unwanted := range []string{"posts/draft.html", "hidden.html"} {
		if _, ok := out[unwanted]; ok {
			t.Errorf("%s should not be built", unwanted)
		}
	}
}

func TestRenderPost(t *testing.T) {
	post := render(t)["posts/first.html"]
	for _, want := range []string{
		`<title>First · My Blog</title>`,
		`<h2 id="intro">Intro</h2>`,
		`href="#details"`, // table of contents
		`<div class="code-block"><div class="code-title"><span>go</span>`,
		`class="chroma"`, // highlighted code
		`<a class="post-nav-next" href="/posts/second">`,
		`<link rel="icon" href="/favicon.svg?v=`, // icons have a version, so browsers refetch them
	} {
		if !strings.Contains(post, want) {
			t.Errorf("post is missing %q", want)
		}
	}
}

func TestRenderEscapesAndSkipsUnsafeCSS(t *testing.T) {
	out := render(t)
	if !strings.Contains(out["index.html"], "Second &lt;b&gt;") {
		t.Error("title is not escaped")
	}
	if strings.Contains(out["assets/style.css"], "red;}") {
		t.Error("unsafe color reached the CSS")
	}
	if !strings.Contains(out["assets/style.css"], "--accent:#00add8") {
		t.Error("config color is missing from the CSS")
	}
}

// withoutBodies drops the bodies of every article but the posts in keep, like the index.
func withoutBodies(c port.Content, keep ...string) port.Content {
	c.Posts = slices.Clone(c.Posts)
	for i := range c.Posts {
		if !slices.Contains(keep, c.Posts[i].Slug) {
			c.Posts[i].Body = ""
		}
	}
	c.Pages = slices.Clone(c.Pages)
	for i := range c.Pages {
		c.Pages[i].Body = ""
	}
	return c
}

func TestRenderPostsMatchesFullRender(t *testing.T) {
	full := render(t)
	r, _ := New()
	files, err := r.RenderPosts(withoutBodies(testContent(), "first", "second"), []string{"first", "second"}, []string{"Go"})
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, f := range files {
		got = append(got, f.Path)
		if f.Delete {
			t.Errorf("%s must not be deleted", f.Path)
		} else if string(f.Content) != full[f.Path] {
			t.Errorf("%s differs from the full render", f.Path)
		}
	}
	slices.Sort(got)
	if strings.Join(got, ",") != "archive.html,index.html,posts/first.html,posts/second.html,tags.html,tags/go.html" {
		t.Fatalf("built %v", got)
	}
}

func TestRenderPostsDeletes(t *testing.T) {
	c := testContent()
	c.Posts[0].Tags = nil // first is the only post tagged Go
	r, _ := New()
	files, err := r.RenderPosts(c, []string{"first", "draft", "gone"}, []string{"Go"})
	if err != nil {
		t.Fatal(err)
	}
	deleted := map[string]bool{}
	for _, f := range files {
		deleted[f.Path] = f.Delete
	}
	for _, p := range []string{"tags/go.html", "posts/draft.html", "posts/gone.html"} {
		if !deleted[p] {
			t.Errorf("%s must be deleted", p)
		}
	}
	if d, ok := deleted["posts/first.html"]; !ok || d {
		t.Error("posts/first.html must be built")
	}
}

func TestRenderPage(t *testing.T) {
	c := testContent()
	c.Config.Pages = append(c.Config.Pages, "uses")
	c.Pages = append(c.Pages, port.Article{Slug: "uses", Title: "Uses", Body: "My **desk**."})
	r, _ := New()
	full, err := r.Render(c)
	if err != nil {
		t.Fatal(err)
	}

	files, err := r.RenderPage(c, "uses")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(full, func(f port.File) bool { return f.Path == "uses.html" })
	if len(files) != 1 || i < 0 || string(files[0].Content) != string(full[i].Content) {
		t.Fatal("the page must match the full render")
	}
	if files, _ := r.RenderPage(c, "hidden"); len(files) != 0 {
		t.Fatal("a page out of the menu has no file")
	}
}

func TestPreview(t *testing.T) {
	r, _ := New()
	page, err := r.Preview(testContent().Config, "dark")
	if err != nil {
		t.Fatal(err)
	}
	s := string(page)
	if !strings.Contains(s, `data-theme="dark"`) || !strings.Contains(s, "<style>") || strings.Contains(s, "/assets/style.css") {
		t.Fatalf("preview is not self-contained dark page")
	}
}

func TestFonts(t *testing.T) {
	r, _ := New()
	names := []string{}
	for _, f := range r.Fonts() {
		names = append(names, f.Name)
	}
	if !slices.Contains(names, "Inter") || !slices.Contains(names, "JetBrains Mono") {
		t.Fatalf("fonts = %v", names)
	}
}
