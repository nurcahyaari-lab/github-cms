package port

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// SiteConfigKey is the file name of the blog config (content/config.json).
const SiteConfigKey = "config"

// Layouts are the home page layouts the blog supports.
var Layouts = []string{"grid", "list", "magazine"}

// SiteConfig controls how the blog looks. The blog UI reads it at build time.
type SiteConfig struct {
	Title string `json:"title"`
	// URL is where the blog is published, like https://me.github.io. Share links use it.
	URL         string `json:"url"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Avatar      string `json:"avatar"`
	Links       []Link `json:"links"`
	Layout      string `json:"layout"`
	// Pages lists the nav items to show: "archive", "tags" or a page slug.
	Pages []string `json:"pages"`
	// Share lists the share buttons under each post, by ShareTarget ID.
	// Empty hides the share block; missing (nil) means DefaultShare.
	Share []string `json:"share"`
	// Discussion turns on comments and reactions under each post.
	Discussion Discussion `json:"discussion"`
	// Analytics counts the readers.
	Analytics Analytics `json:"analytics"`
	Fonts     Fonts     `json:"fonts"`
	Theme     Theme     `json:"theme"`
}

// Analytics counts readers with GoatCounter (https://www.goatcounter.com): free
// for personal sites, no cookies, and the admin reads the numbers from its API.
type Analytics struct {
	// GoatCounter is the site code: "me" for me.goatcounter.com. Empty turns counting off.
	GoatCounter string `json:"goatcounter"`
	// ShowViews shows how many people read each post, on the post.
	ShowViews bool `json:"show_views"`
}

// goatCounterCode is a GoatCounter site code, the first part of its domain.
var goatCounterCode = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,49}$`)

func (SiteConfig) Key() string { return SiteConfigKey }

// Discussion is the comments and reactions under each post. They use giscus
// (https://giscus.app), which keeps them in GitHub Discussions of the blog repo,
// so readers sign in with GitHub. Comments and reactions turn on and off on their own.
type Discussion struct {
	Comments  bool `json:"comments"`
	Reactions bool `json:"reactions"`
	// DiscussionTarget is filled by the server when discussions are turned on.
	DiscussionTarget
}

// DiscussionTarget is where giscus keeps the discussions: a repo and one of its
// discussion categories.
type DiscussionTarget struct {
	Repo       string `json:"repo,omitempty"` // owner/name
	RepoID     string `json:"repo_id,omitempty"`
	Category   string `json:"category,omitempty"`
	CategoryID string `json:"category_id,omitempty"`
}

// On reports if comments or reactions are turned on.
func (d Discussion) On() bool { return d.Comments || d.Reactions }

// Ready reports if the blog can show the discussion: it is on and knows its repo.
func (d Discussion) Ready() bool {
	t := d.DiscussionTarget
	return d.On() && t.Repo != "" && t.RepoID != "" && t.Category != "" && t.CategoryID != ""
}

// ShareTarget is a way readers can share a post.
type ShareTarget struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ShareTargets are all the share buttons the blog can show, in the order they appear.
var ShareTargets = []ShareTarget{
	{ID: "native", Label: "Share sheet (phones and some browsers)"},
	{ID: "copy", Label: "Copy link"},
	{ID: "x", Label: "X"},
	{ID: "linkedin", Label: "LinkedIn"},
	{ID: "threads", Label: "Threads"},
	{ID: "facebook", Label: "Facebook"},
	{ID: "telegram", Label: "Telegram"},
	{ID: "whatsapp", Label: "WhatsApp"},
	{ID: "email", Label: "Email"},
}

// DefaultShare are the share buttons of a new blog.
var DefaultShare = []string{"native", "copy", "x", "linkedin"}

// isShareTarget reports if id is a known share button.
func isShareTarget(id string) bool {
	return slices.ContainsFunc(ShareTargets, func(t ShareTarget) bool { return t.ID == id })
}

var (
	hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)
	fontName = regexp.MustCompile(`^[A-Za-z0-9 ]+$`)
)

// Normalize trims the text fields.
func (c *SiteConfig) Normalize() {
	c.Title = strings.TrimSpace(c.Title)
	c.URL = strings.TrimRight(strings.TrimSpace(c.URL), "/")
	c.Description = strings.TrimSpace(c.Description)
	c.Author = strings.TrimSpace(c.Author)
	c.Analytics.GoatCounter = strings.ToLower(strings.TrimSpace(c.Analytics.GoatCounter))
}

// Validate checks the config before it is saved. Colors and fonts end up in the
// blog CSS, so only safe values are allowed.
func (c SiteConfig) Validate() error {
	if c.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalid)
	}
	if u, err := url.Parse(c.URL); c.URL != "" && (err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "") {
		return fmt.Errorf("%w: site URL must look like https://me.github.io", ErrInvalid)
	}
	if c.Analytics.GoatCounter != "" && !goatCounterCode.MatchString(c.Analytics.GoatCounter) {
		return fmt.Errorf("%w: the GoatCounter code is the first part of your GoatCounter address, like \"me\" for me.goatcounter.com", ErrInvalid)
	}
	if c.Discussion.On() && c.URL == "" {
		// The blog gives giscus its own theme file, and giscus needs its full URL.
		return fmt.Errorf("%w: comments and reactions need the site URL", ErrInvalid)
	}
	for _, id := range c.Share {
		if !isShareTarget(id) {
			return fmt.Errorf("%w: unknown share button %q", ErrInvalid, id)
		}
	}
	if !slices.Contains(Layouts, c.Layout) {
		return fmt.Errorf("%w: layout must be one of %v", ErrInvalid, Layouts)
	}
	for _, f := range []string{c.Fonts.Body, c.Fonts.Heading, c.Fonts.Mono} {
		if !fontName.MatchString(f) {
			return fmt.Errorf("%w: font %q is not valid", ErrInvalid, f)
		}
	}
	for _, p := range []Palette{c.Theme.Light, c.Theme.Dark} {
		for _, color := range p.colors() {
			if !hexColor.MatchString(color) {
				return fmt.Errorf("%w: color %q must look like #1a2b3c", ErrInvalid, color)
			}
		}
	}
	return nil
}

type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Fonts struct {
	Body    string `json:"body"`
	Heading string `json:"heading"`
	Mono    string `json:"mono"`
}

type Theme struct {
	Light Palette `json:"light"`
	Dark  Palette `json:"dark"`
}

// Palette is the colors of one mode (light or dark).
type Palette struct {
	Background string `json:"bg"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	Accent     string `json:"accent"`
	Border     string `json:"border"`
	Code       string `json:"code"`
}

// colors returns every color of the palette.
func (p Palette) colors() []string {
	return []string{p.Background, p.Surface, p.Text, p.Muted, p.Accent, p.Border, p.Code}
}

// DiscussionSetup turns on GitHub Discussions for the blog repo and finds the
// category giscus should use.
type DiscussionSetup interface {
	SetupDiscussions(ctx context.Context) (DiscussionTarget, error)
}

type SiteConfigService interface {
	Get(ctx context.Context) (SiteConfig, error)
	Update(ctx context.Context, c SiteConfig) (SiteConfig, error)
	// Defaults is the config of a new blog.
	Defaults(ctx context.Context) SiteConfig
}

// WithDefaults fills empty fields of c from d. A config saved by an older version
// may miss fields that were added later, like the code block color.
func (c SiteConfig) WithDefaults(d SiteConfig) SiteConfig {
	fill := func(v *string, def string) {
		if *v == "" {
			*v = def
		}
	}
	if c.Share == nil {
		c.Share = d.Share
	}
	fill(&c.Title, d.Title)
	fill(&c.URL, d.URL)
	fill(&c.Layout, d.Layout)
	fill(&c.Fonts.Body, d.Fonts.Body)
	fill(&c.Fonts.Heading, d.Fonts.Heading)
	fill(&c.Fonts.Mono, d.Fonts.Mono)
	for _, p := range []struct{ c, d *Palette }{{&c.Theme.Light, &d.Theme.Light}, {&c.Theme.Dark, &d.Theme.Dark}} {
		fill(&p.c.Background, p.d.Background)
		fill(&p.c.Surface, p.d.Surface)
		fill(&p.c.Text, p.d.Text)
		fill(&p.c.Muted, p.d.Muted)
		fill(&p.c.Accent, p.d.Accent)
		fill(&p.c.Border, p.d.Border)
		fill(&p.c.Code, p.d.Code)
	}
	return c
}
