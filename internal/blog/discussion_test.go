package blog

import (
	"strings"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/port"
)

var target = port.DiscussionTarget{Repo: "me/me.github.io", RepoID: "R_1", Category: "Announcements", CategoryID: "DIC_1"}

func renderFiles(t *testing.T, c port.Content) map[string]string {
	t.Helper()
	r, _ := New()
	files, err := r.Render(c)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Path] = string(f.Content)
	}
	return out
}

func TestRenderDiscussionOff(t *testing.T) {
	out := render(t)
	if strings.Contains(out["posts/first.html"], "giscus") {
		t.Fatal("no giscus when comments and reactions are off")
	}
	if _, ok := out["assets/giscus-dark.css"]; ok {
		t.Fatal("no giscus theme when comments and reactions are off")
	}
}

func TestRenderComments(t *testing.T) {
	c := testContent()
	c.Config.Discussion = port.Discussion{Comments: true, Reactions: true, DiscussionTarget: target}
	out := renderFiles(t, c)

	post := out["posts/first.html"]
	for _, want := range []string{`class="giscus"`, `data-repo="me/me.github.io"`, `data-category-id="DIC_1"`, `data-term="/posts/first"`, `data-reactions="1"`, `data-theme-dark="https://me.github.io/assets/giscus-dark.css?v=`} {
		if !strings.Contains(post, want) {
			t.Errorf("post is missing %s", want)
		}
	}
	dark := out["assets/giscus-dark.css"]
	if !strings.HasPrefix(dark, `@import url("https://giscus.app/themes/dark.css");`) || !strings.Contains(dark, "--color-accent-fg: #00add8;") {
		t.Fatalf("dark theme = %s", dark)
	}
	if strings.Contains(dark, "red;}") {
		t.Fatal("unsafe colors must be skipped")
	}
	if strings.Contains(dark, ".gsc-comments") {
		t.Fatal("comments are on, so they must show")
	}
}

func TestRenderReactionsOnly(t *testing.T) {
	c := testContent()
	c.Config.Discussion = port.Discussion{Reactions: true, DiscussionTarget: target}
	out := renderFiles(t, c)
	if !strings.Contains(out["posts/first.html"], "react first.md") {
		t.Fatal("post must show reactions")
	}
	if !strings.Contains(out["assets/giscus-light.css"], ".gsc-comments { display: none") {
		t.Fatal("the theme must hide the comments")
	}
}

func TestRenderDiscussionNotReady(t *testing.T) {
	c := testContent()
	c.Config.Discussion = port.Discussion{Comments: true} // the repo is not known yet
	if strings.Contains(renderFiles(t, c)["posts/first.html"], "giscus") {
		t.Fatal("no giscus without a repo")
	}
}

func TestPreviewDiscussion(t *testing.T) {
	cfg := testContent().Config
	cfg.Discussion = port.Discussion{Comments: true}
	r, _ := New()
	page, err := r.Preview(cfg, "light")
	if err != nil {
		t.Fatal(err)
	}
	s := string(page)
	if !strings.Contains(s, "discussion-preview") || strings.Contains(s, `class="giscus"`) {
		t.Fatal("preview shows a placeholder, not giscus")
	}
}

func TestRenderAnalytics(t *testing.T) {
	if strings.Contains(render(t)["index.html"], "gc.zgo.at/count.js") {
		t.Fatal("no counting when it is off")
	}

	c := testContent()
	c.Config.Analytics = port.Analytics{GoatCounter: "me"}
	out := renderFiles(t, c)
	if !strings.Contains(out["index.html"], `data-goatcounter="https://me.goatcounter.com/count"`) {
		t.Fatal("every page must count")
	}
	if strings.Contains(out["posts/first.html"], `class="views"`) {
		t.Fatal("the read count is off")
	}

	c.Config.Analytics.ShowViews = true
	if !strings.Contains(renderFiles(t, c)["posts/first.html"], `class="views" data-goatcounter="me" data-path="/posts/first"`) {
		t.Fatal("the post must show its read count")
	}

	r, _ := New()
	page, _ := r.Preview(c.Config, "dark")
	if strings.Contains(string(page), "gc.zgo.at/count.js") || strings.Contains(string(page), `class="views"`) {
		t.Fatal("the admin preview must not count")
	}
}
