// Package blog renders the static blog: plain HTML, CSS and JS that GitHub Pages
// serves straight from the repo. There is no build step.
package blog

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"

	"github.com/nurcahyaari/github-cms/internal/port"
	slugpkg "github.com/nurcahyaari/github-cms/pkg/slug"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed assets
var assetFS embed.FS

// Renderer turns posts, pages and the site config into the files of the blog.
type Renderer struct {
	pages map[string]*template.Template
	md    goldmark.Markdown
	fonts []font
	css   string // tokens + prose + site styles, before the site config
	icons []port.File
	// iconVersion is a hash of the icons, added to their URLs.
	iconVersion string
	js          string
	sample      string // markdown shown in the Appearance preview
}

type font struct {
	port.Font
	Axes string `json:"axes"` // Google Fonts axes, e.g. "wght@400;700"
}

// New loads the templates and assets.
func New() (*Renderer, error) {
	r := &Renderer{pages: map[string]*template.Template{}, md: newMarkdown()}

	base, err := template.New("").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/partials.html")
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"home", "post", "archive", "tags", "tag", "page", "about", "projects", "404"} {
		t, err := template.Must(base.Clone()).ParseFS(templateFS, "templates/"+name+".html")
		if err != nil {
			return nil, err
		}
		r.pages[name] = t
	}

	var css strings.Builder
	for _, f := range []string{"tokens.css", "prose.css", "site.css"} {
		b, err := fs.ReadFile(assetFS, "assets/"+f)
		if err != nil {
			return nil, err
		}
		css.Write(b)
		css.WriteString("\n")
	}
	r.css = css.String()

	js, err := fs.ReadFile(assetFS, "assets/blog.js")
	if err != nil {
		return nil, err
	}
	r.js = string(js)

	var iconBytes []byte
	for _, name := range []string{"favicon.svg", "favicon.ico", "apple-touch-icon.png"} {
		icon, err := fs.ReadFile(assetFS, "assets/"+name)
		if err != nil {
			return nil, err
		}
		r.icons = append(r.icons, port.File{Path: name, Content: icon})
		iconBytes = append(iconBytes, icon...)
	}
	r.iconVersion = shortHash(string(iconBytes))

	sample, err := fs.ReadFile(assetFS, "assets/sample.md")
	if err != nil {
		return nil, err
	}
	r.sample = string(sample)

	fontsJSON, err := fs.ReadFile(assetFS, "assets/fonts.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(fontsJSON, &r.fonts); err != nil {
		return nil, fmt.Errorf("fonts.json: %w", err)
	}
	return r, nil
}

var funcs = template.FuncMap{
	"lower": strings.ToLower,
	"has":   func(list []string, v string) bool { return slices.Contains(list, v) },
}

// Fonts lists the fonts the site config can use.
func (r *Renderer) Fonts() []port.Font {
	out := make([]port.Font, len(r.fonts))
	for i, f := range r.fonts {
		out[i] = f.Font
	}
	return out
}

// Render builds every file of the blog.
func (r *Renderer) Render(c port.Content) ([]port.File, error) {
	b, err := r.newBuild(c)
	if err != nil {
		return nil, err
	}

	b.home()
	for i := range b.posts {
		b.post(i)
	}
	for i := range b.pages {
		b.page(i)
	}
	if b.site.Has("about") {
		about, err := r.profileView(c.Profile, c.Config)
		if err != nil {
			return nil, err
		}
		b.add("about.html", "about", view{Path: "/about", Title: "About", Description: about.Headline, Profile: &about})
	}
	if b.site.Has("projects") {
		b.add("projects.html", "projects", view{Path: "/projects", Title: "Projects", Projects: c.Projects.Sorted()})
	}
	b.archive()
	b.tags(nil)
	b.add("404.html", "404", view{Title: "Not found"})
	if b.err != nil {
		return nil, b.err
	}

	files := append(b.files, b.giscus...)
	files = append(files,
		port.File{Path: "assets/style.css", Content: []byte(b.style)},
		port.File{Path: "assets/blog.js", Content: []byte(r.js)},
		// Tells GitHub Pages to serve the files as they are, without Jekyll.
		port.File{Path: ".nojekyll", Content: []byte{}},
	)

	// Icons: SVG for modern browsers, ICO for older ones and crawlers, PNG for iOS.
	return append(files, r.icons...), nil
}

// RenderPosts builds the files that change when the posts in slugs change: their
// pages and the listings. A post or tag with no page any more comes back as a delete.
func (r *Renderer) RenderPosts(c port.Content, slugs, tags []string) ([]port.File, error) {
	b, err := r.newBuild(c)
	if err != nil {
		return nil, err
	}

	b.home()
	b.archive()
	want := map[string]bool{}
	for _, t := range tags {
		want[tagURL(t)] = true
	}
	b.tags(want)

	for _, s := range slugs {
		i := slices.IndexFunc(b.posts, func(p postView) bool { return p.Slug == s })
		if i < 0 {
			b.remove(fileOf(postURL(s)))
			continue
		}
		b.post(i)
	}
	return b.files, b.err
}

// RenderPage builds the static page with this slug, if it is in the menu.
func (r *Renderer) RenderPage(c port.Content, slug string) ([]port.File, error) {
	b, err := r.newBuild(c)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(b.pages, func(p postView) bool { return p.Slug == slug }); i >= 0 {
		b.page(i)
	}
	return b.files, b.err
}

// build collects the files of one render. The first error stops it.
type build struct {
	r     *Renderer
	c     port.Content
	style string
	// giscus are the theme files of the comments, when they are on.
	giscus []port.File
	site   siteView
	assets assets
	posts  []postView // published, newest first
	pages  []postView // in the menu, in menu order
	files  []port.File
	err    error
}

func (r *Renderer) newBuild(c port.Content) (*build, error) {
	posts, err := r.postViews(port.Published(c.Posts))
	if err != nil {
		return nil, err
	}
	pages, err := r.postViews(enabledPages(c.Pages, c.Config.Pages))
	if err != nil {
		return nil, err
	}
	for i := range pages {
		pages[i].URL = "/" + pages[i].Slug
	}

	style := r.styleCSS(c.Config)
	b := &build{
		r:     r,
		c:     c,
		style: style,
		site:  r.siteView(c.Config, c.Profile, pages),
		assets: assets{
			StyleURL:    "/assets/style.css?v=" + shortHash(style),
			ScriptURL:   "/assets/blog.js?v=" + shortHash(r.js),
			IconVersion: r.iconVersion,
		},
		posts: posts,
		pages: pages,
	}
	if c.Config.Discussion.Ready() && c.Config.URL != "" {
		b.giscusThemes()
	}
	return b, nil
}

// giscusThemes builds a giscus theme for each color mode, in the blog's colors.
// giscus loads them from the live blog, so their URLs are full URLs.
func (b *build) giscusThemes() {
	cfg := b.c.Config
	for _, m := range []struct {
		name string
		p    port.Palette
		url  *string
	}{{"light", cfg.Theme.Light, &b.assets.GiscusLight}, {"dark", cfg.Theme.Dark, &b.assets.GiscusDark}} {
		css := giscusCSS(m.name, m.p, cfg.Discussion.Comments)
		file := "assets/giscus-" + m.name + ".css"
		*m.url = cfg.URL + "/" + file + "?v=" + shortHash(css)
		b.giscus = append(b.giscus, port.File{Path: file, Content: []byte(css)})
	}
}

func (b *build) add(file, tpl string, v view) {
	if b.err != nil {
		return
	}
	v.Site, v.Assets = b.site, b.assets
	out, err := b.r.exec(tpl, v)
	if err != nil {
		b.err = fmt.Errorf("render %s: %w", file, err)
		return
	}
	b.files = append(b.files, port.File{Path: file, Content: out})
}

func (b *build) remove(file string) {
	b.files = append(b.files, port.File{Path: file, Delete: true})
}

func (b *build) home() {
	home := view{Path: "/", Posts: b.posts, Projects: b.c.Projects.Sorted(), Tags: byTag(b.posts)}
	if len(home.Posts) > homePosts {
		home.Posts, home.MorePosts = home.Posts[:homePosts], true
	}
	if len(home.Projects) > homeProjects {
		home.Projects = home.Projects[:homeProjects]
	}
	b.add("index.html", "home", home)
}

// post builds the page of posts[i], with links to the posts next to it.
func (b *build) post(i int) {
	p := &b.posts[i]
	v := view{Path: p.URL, Title: p.Title, Description: p.Summary, Post: p}
	if i+1 < len(b.posts) {
		v.Prev = &b.posts[i+1]
	}
	if i > 0 {
		v.Next = &b.posts[i-1]
	}
	b.add(fileOf(p.URL), "post", v)
}

func (b *build) page(i int) {
	p := &b.pages[i]
	b.add(p.Slug+".html", "page", view{Path: p.URL, Title: p.Title, Description: p.Summary, Post: p})
}

func (b *build) archive() {
	if b.site.Has("archive") {
		b.add("archive.html", "archive", view{Path: "/archive", Title: "Archive", Years: byYear(b.posts)})
	}
}

// tags builds the tags page and the tag pages. With only set, it builds just the
// tag pages whose URL is in it, and deletes the ones that no post uses any more.
func (b *build) tags(only map[string]bool) {
	if !b.site.Has("tags") {
		return
	}
	tags := byTag(b.posts)
	b.add("tags.html", "tags", view{Path: "/tags", Title: "Tags", Tags: tags})
	for i := range tags {
		if only != nil && !only[tags[i].URL] {
			continue
		}
		delete(only, tags[i].URL)
		b.add(fileOf(tags[i].URL), "tag", view{Path: tags[i].URL, Title: "#" + tags[i].Name, Tag: &tags[i]})
	}
	for _, url := range slices.Sorted(maps.Keys(only)) {
		b.remove(fileOf(url))
	}
}

func postURL(slug string) string { return "/posts/" + slug }

func tagURL(tag string) string { return "/tags/" + slugpkg.Make(tag) }

// fileOf is the file that serves a page URL: /posts/a is posts/a.html.
func fileOf(url string) string { return strings.TrimPrefix(url, "/") + ".html" }

// Preview renders a sample post with config, with CSS and JS inlined.
func (r *Renderer) Preview(config port.SiteConfig, theme string) ([]byte, error) {
	if theme != "dark" {
		theme = "light"
	}
	posts, err := r.postViews([]port.Article{{Slug: "preview", Title: "A sample post", Summary: "This is how your posts will look.", Tags: []string{"go", "design"}, Body: r.sample}})
	if err != nil {
		return nil, err
	}
	return r.exec("post", view{
		Site:   r.siteView(config, port.Profile{}, nil),
		Assets: assets{InlineStyle: template.CSS(r.styleCSS(config)), InlineScript: template.JS(r.js)},
		Theme:  theme,
		Title:  posts[0].Title,
		Post:   &posts[0],
	})
}

func (r *Renderer) exec(name string, v view) ([]byte, error) {
	var b bytes.Buffer
	err := r.pages[name].ExecuteTemplate(&b, "layout", v)
	return b.Bytes(), err
}

// styleCSS is the full stylesheet: base styles plus the site's colors and fonts.
func (r *Renderer) styleCSS(c port.SiteConfig) string {
	return r.css + "\n/* Site config */\n" + r.themeCSS(c)
}

var (
	safeColor = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)
	safeFont  = regexp.MustCompile(`^[A-Za-z0-9 ]+$`)
)

// themeCSS turns the config colors and fonts into CSS variables. Unsafe values are skipped.
func (r *Renderer) themeCSS(c port.SiteConfig) string {
	palette := func(p port.Palette) string {
		var b strings.Builder
		for _, kv := range [][2]string{
			{"bg", p.Background}, {"surface", p.Surface}, {"text", p.Text},
			{"muted", p.Muted}, {"accent", p.Accent}, {"border", p.Border}, {"code", p.Code},
		} {
			if safeColor.MatchString(kv[1]) {
				fmt.Fprintf(&b, "--%s:%s;", kv[0], kv[1])
			}
		}
		return b.String()
	}

	var fonts strings.Builder
	for _, kv := range [][3]string{
		{"body", c.Fonts.Body, "sans-serif"},
		{"heading", c.Fonts.Heading, "sans-serif"},
		{"mono", c.Fonts.Mono, "monospace"},
	} {
		if safeFont.MatchString(kv[1]) {
			fmt.Fprintf(&fonts, "--font-%s:%s;", kv[0], r.fontStack(kv[1], kv[2]))
		}
	}

	return fmt.Sprintf(`html:root[data-theme="light"]{%s}`+"\n"+`html:root[data-theme="dark"]{%s}`+"\n"+`html:root{%s}`+"\n",
		palette(c.Theme.Light), palette(c.Theme.Dark), fonts.String())
}

var fallbackFonts = map[string]string{
	"serif":      `Georgia, serif`,
	"sans-serif": `system-ui, sans-serif`,
	"monospace":  `ui-monospace, SFMono-Regular, Menlo, monospace`,
}

func (r *Renderer) font(name string) (font, bool) {
	for _, f := range r.fonts {
		if f.Name == name {
			return f, true
		}
	}
	return font{}, false
}

func (r *Renderer) fontStack(name, category string) string {
	if f, ok := r.font(name); ok {
		category = f.Category
	}
	return fmt.Sprintf(`"%s", %s`, name, fallbackFonts[category])
}

// fontsURL is the Google Fonts stylesheet for the config fonts.
func (r *Renderer) fontsURL(f port.Fonts) string {
	seen := map[string]bool{}
	var families []string
	for _, name := range []string{f.Body, f.Heading, f.Mono} {
		if name == "" || seen[name] || !safeFont.MatchString(name) {
			continue
		}
		seen[name] = true
		family := "family=" + strings.ReplaceAll(name, " ", "+")
		if ft, ok := r.font(name); ok && ft.Axes != "" {
			family += ":" + ft.Axes
		}
		families = append(families, family)
	}
	return "https://fonts.googleapis.com/css2?" + strings.Join(families, "&") + "&display=swap"
}

// giscusCSS is a giscus theme: its built-in light or dark theme with the blog's
// colors on top. With comments off it hides them and keeps only the reactions.
func giscusCSS(base string, p port.Palette, comments bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "@import url(\"https://giscus.app/themes/%s.css\");\n", base)
	b.WriteString("main {")
	for _, kv := range [][2]string{
		{"canvas-default", p.Background}, {"canvas-overlay", p.Surface}, {"canvas-subtle", p.Surface},
		{"canvas-inset", p.Code}, {"fg-default", p.Text}, {"fg-muted", p.Muted}, {"fg-subtle", p.Muted},
		{"border-default", p.Border}, {"border-muted", p.Border}, {"accent-fg", p.Accent},
	} {
		if safeColor.MatchString(kv[1]) {
			fmt.Fprintf(&b, "\n  --color-%s: %s;", kv[0], kv[1])
		}
	}
	b.WriteString("\n}\n")
	if !comments {
		// The comment count, the comment box and the comments.
		b.WriteString(".gsc-comments { display: none !important; }\n")
	}
	return b.String()
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:4])
}
