package blog

import (
	"html/template"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

// view is the data every template gets.
type view struct {
	Site        siteView
	Assets      assets
	Theme       string // set in previews to force light or dark
	Path        string // URL of this page, to mark the active menu item
	Title       string
	Description string

	Posts    []postView
	Post     *postView
	Prev     *postView // older post
	Next     *postView // newer post
	Tags     []tagView
	Tag      *tagView
	Years    []yearView
	Profile  *profileView
	Projects []port.Project
	// MorePosts is set on the home page when there are older posts than it shows.
	MorePosts bool
}

// homePosts and homeProjects are how many the home page shows.
const (
	homePosts    = 8
	homeProjects = 4
)

// profileView is the About page.
type profileView struct {
	port.Profile
	BioHTML template.HTML
}

func (r *Renderer) profileView(p port.Profile, c port.SiteConfig) (profileView, error) {
	if p.Name == "" {
		p.Name = c.Author
	}
	if p.Name == "" {
		p.Name = c.Title
	}
	bio, _, _, err := r.renderMarkdown(p.Bio)
	return profileView{Profile: p, BioHTML: template.HTML(bio)}, err
}

type assets struct {
	// IconVersion changes when the icons change, so browsers fetch them again.
	IconVersion  string
	StyleURL     string
	ScriptURL    string
	InlineStyle  template.CSS
	InlineScript template.JS
	// GiscusLight and GiscusDark are the comment themes, when comments or reactions are on.
	GiscusLight string
	GiscusDark  string
}

type siteView struct {
	port.SiteConfig
	FontsURL string
	Nav      []navItem
	Year     int
	// Owner is the person behind the blog, for the shell prompt and the home intro.
	Owner owner
}

// owner is how the blog introduces its author, terminal style: "ari@tokyo ~ $ whoami".
type owner struct {
	Name  string // "Ari Nurcahya"
	User  string // "ari"
	Host  string // "tokyo"
	Intro string // one line about them
}

// newOwner reads the author from the profile, then falls back to the site config.
func newOwner(p port.Profile, c port.SiteConfig) owner {
	o := owner{Name: p.Name, Intro: p.Headline}
	if o.Name == "" {
		o.Name = c.Author
	}
	if o.Name == "" {
		o.Name = c.Title
	}
	if o.Intro == "" {
		o.Intro = c.Description
	}
	o.User = firstWord(o.Name, "me")
	o.Host = firstWord(p.Location, "blog")
	return o
}

// firstWord returns the first word of s as a lowercase shell-safe name.
func firstWord(s, fallback string) string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ' ' || r == ',' })
	if len(fields) == 0 {
		return fallback
	}
	if w := nonIdent.ReplaceAllString(fields[0], ""); w != "" {
		return w
	}
	return fallback
}

// Has reports if a built-in page (archive, tags) is turned on.
func (s siteView) Has(id string) bool { return slices.Contains(s.Pages, id) }

// Byline is who wrote the posts.
func (s siteView) Byline() string {
	if s.Author != "" {
		return s.Author
	}
	return s.Title
}

type navItem struct {
	Label string
	URL   string
}

// Active reports if the item links to the page at path.
func (n navItem) Active(path string) bool {
	return n.URL == path || (n.URL == "/" && strings.HasPrefix(path, "/posts/")) ||
		(n.URL == "/tags" && strings.HasPrefix(path, "/tags/"))
}

type postView struct {
	Slug     string
	URL      string
	Title    string
	Summary  string
	Tags     []tagLink
	Date     time.Time
	DateText string
	DateISO  string
	Minutes  int
	HTML     template.HTML
	TOC      []heading
}

// File is the post's markdown file name, shown in listings like "ls posts/".
func (p postView) File() string { return p.Slug + ".md" }

type shareLink struct {
	Label string
	URL   string
}

// shareURL builds the share link of each site, for a page URL and title.
// The share sheet and copy buttons are not links, so they are not here.
var shareURL = map[string]func(page, title string) string{
	"x": func(page, title string) string {
		return "https://x.com/intent/post?" + query("text", title, "url", page)
	},
	"linkedin": func(page, _ string) string {
		return "https://www.linkedin.com/sharing/share-offsite/?" + query("url", page)
	},
	"threads": func(page, title string) string {
		return "https://www.threads.net/intent/post?" + query("text", title+" "+page)
	},
	"facebook": func(page, _ string) string { return "https://www.facebook.com/sharer/sharer.php?" + query("u", page) },
	"telegram": func(page, title string) string { return "https://t.me/share/url?" + query("url", page, "text", title) },
	"whatsapp": func(page, title string) string { return "https://wa.me/?" + query("text", title+" "+page) },
	"email":    func(page, title string) string { return "mailto:?" + query("subject", title, "body", page) },
}

// query encodes key, value pairs as a URL query.
func query(kv ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v.Encode()
}

// ShareLinks returns a link for each chosen share button that opens a "share this"
// form on that site. base is the site URL; without it there are no links.
func (p postView) ShareLinks(base string, chosen []string) []shareLink {
	if base == "" {
		return nil
	}
	var links []shareLink
	for _, t := range port.ShareTargets {
		build, ok := shareURL[t.ID]
		if ok && slices.Contains(chosen, t.ID) {
			links = append(links, shareLink{Label: strings.ToLower(t.Label), URL: build(base+p.URL, p.Title)})
		}
	}
	return links
}

type tagLink struct {
	Name string
	URL  string
}

type tagView struct {
	tagLink
	Posts []postView
}

type yearView struct {
	Year  int
	Posts []postView
}

var nonIdent = regexp.MustCompile(`[^a-z0-9]+`)

func (r *Renderer) siteView(c port.SiteConfig, p port.Profile, pages []postView) siteView {
	nav := []navItem{{Label: "Posts", URL: "/"}}
	for _, id := range c.Pages {
		switch id {
		case "archive":
			nav = append(nav, navItem{Label: "Archive", URL: "/archive"})
		case "tags":
			nav = append(nav, navItem{Label: "Tags", URL: "/tags"})
		case "about":
			nav = append(nav, navItem{Label: "About", URL: "/about"})
		case "projects":
			nav = append(nav, navItem{Label: "Projects", URL: "/projects"})
		default:
			for _, p := range pages {
				if p.Slug == id {
					nav = append(nav, navItem{Label: p.Title, URL: p.URL})
				}
			}
		}
	}

	return siteView{SiteConfig: c, FontsURL: r.fontsURL(c.Fonts), Nav: nav, Year: time.Now().Year(), Owner: newOwner(p, c)}
}

func (r *Renderer) postViews(items []port.Article) ([]postView, error) {
	out := make([]postView, 0, len(items))
	for _, a := range items {
		body, toc, minutes, err := r.renderMarkdown(a.Body)
		if err != nil {
			return nil, err
		}
		p := postView{
			Slug:    a.Slug,
			URL:     postURL(a.Slug),
			Title:   a.Title,
			Summary: a.Summary,
			Date:    a.Date,
			Minutes: minutes,
			HTML:    template.HTML(body),
			TOC:     toc,
		}
		if !a.Date.IsZero() {
			p.DateText = a.Date.Format("January 2, 2006")
			p.DateISO = a.Date.Format("2006-01-02")
		}
		for _, t := range a.Tags {
			p.Tags = append(p.Tags, tagLink{Name: t, URL: tagURL(t)})
		}
		out = append(out, p)
	}
	return out, nil
}

// enabledPages keeps the pages turned on in the menu, in menu order. Their URL is /<slug>.
// Pages with a reserved slug (like an old "about" page) are skipped: the blog owns those URLs.
func enabledPages(items []port.Article, menu []string) []port.Article {
	var out []port.Article
	for _, id := range menu {
		if slices.Contains(port.ReservedSlugs, id) {
			continue
		}
		for _, a := range items {
			if a.Slug == id && !a.Draft {
				out = append(out, a)
			}
		}
	}
	return out
}

func byYear(posts []postView) []yearView {
	var years []yearView
	for _, p := range posts {
		y := p.Date.Year()
		if len(years) == 0 || years[len(years)-1].Year != y {
			years = append(years, yearView{Year: y})
		}
		years[len(years)-1].Posts = append(years[len(years)-1].Posts, p)
	}
	return years
}

// byTag groups posts by tag, most used first.
func byTag(posts []postView) []tagView {
	index := map[string]int{}
	var tags []tagView
	for _, p := range posts {
		for _, t := range p.Tags {
			i, ok := index[t.URL]
			if !ok {
				i = len(tags)
				index[t.URL] = i
				tags = append(tags, tagView{tagLink: t})
			}
			tags[i].Posts = append(tags[i].Posts, p)
		}
	}
	sort.SliceStable(tags, func(i, j int) bool { return len(tags[i].Posts) > len(tags[j].Posts) })
	return tags
}
