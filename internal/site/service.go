// Package site sets up the <user>.github.io repo and publishes the blog to it.
package site

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

const (
	configPath = "content/config.json"
	// manifestPath lists the files the last publish built, so old ones can be removed.
	manifestPath = ".cms/files.json"
)

type Service struct {
	gh       port.GitHub
	posts    port.Repository[port.Article]
	pages    port.Repository[port.Article]
	index    port.Repository[port.Index]
	config   port.Repository[port.SiteConfig]
	profile  port.Repository[port.Profile]
	projects port.Repository[port.ProjectList]
	renderer port.Renderer
	fallback port.ConfigDefaults
}

type Deps struct {
	GitHub   port.GitHub
	Posts    port.Repository[port.Article]
	Pages    port.Repository[port.Article]
	Index    port.Repository[port.Index]
	Config   port.Repository[port.SiteConfig]
	Profile  port.Repository[port.Profile]
	Projects port.Repository[port.ProjectList]
	Renderer port.Renderer
	// Fallback is used when the repo has no config yet.
	Fallback port.ConfigDefaults
}

func NewService(d Deps) *Service {
	return &Service{gh: d.GitHub, posts: d.Posts, pages: d.Pages, index: d.Index, config: d.Config, profile: d.Profile, projects: d.Projects, renderer: d.Renderer, fallback: d.Fallback}
}

func (s *Service) Status(ctx context.Context) (port.SiteStatus, error) {
	var st port.SiteStatus
	repo, err := s.gh.Repo(ctx)
	if errors.Is(err, port.ErrNotFound) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	st.Repo = &repo

	if p, err := s.gh.Pages(ctx); err == nil {
		st.Pages = &p
	}
	if r, err := s.gh.LatestRun(ctx); err == nil {
		st.LastRun = &r
	}
	_, err = s.gh.File(ctx, configPath)
	st.Provisioned = err == nil
	return st, nil
}

// Provision creates whatever is missing, then publishes the blog:
//  1. the <user>.github.io repo,
//  2. GitHub Pages, serving the root of the default branch,
//  3. the site config.
//
// It is safe to run many times.
func (s *Service) Provision(ctx context.Context) (port.SiteStatus, error) {
	repo, err := s.gh.Repo(ctx)
	if errors.Is(err, port.ErrNotFound) {
		repo, err = s.gh.CreateRepo(ctx)
	}
	if err != nil {
		return port.SiteStatus{}, err
	}

	if err := s.servePagesFromBranch(ctx, repo.DefaultBranch); err != nil {
		return port.SiteStatus{}, err
	}

	content, err := s.Load(ctx)
	if err != nil {
		return port.SiteStatus{}, err
	}
	var extra []port.File
	if _, err := s.gh.File(ctx, configPath); errors.Is(err, port.ErrNotFound) {
		file, err := s.config.FileFor(content.Config)
		if err != nil {
			return port.SiteStatus{}, err
		}
		extra = append(extra, file)
	}

	// A new repo may need a moment before its first commit is ready.
	err = retry(ctx, 3, 2*time.Second, func() error { return s.Publish(ctx, "Publish blog", content, extra...) })
	if err != nil {
		return port.SiteStatus{}, err
	}
	return s.Status(ctx)
}

// servePagesFromBranch turns on GitHub Pages, or fixes it when it builds another way
// (for example with GitHub Actions or from a /docs folder).
func (s *Service) servePagesFromBranch(ctx context.Context, branch string) error {
	p, err := s.gh.Pages(ctx)
	if errors.Is(err, port.ErrNotFound) {
		_, err = s.gh.EnablePages(ctx, branch)
		return err
	}
	if err != nil {
		return err
	}
	if p.BuildType != "legacy" || p.Branch != branch || p.Path != "/" {
		return s.gh.UpdatePages(ctx, branch)
	}
	return nil
}

func (s *Service) Rebuild(ctx context.Context) error {
	content, err := s.Load(ctx)
	if err != nil {
		return err
	}
	return s.Publish(ctx, "Rebuild blog", content)
}

// Load reads all content from the repo, with every article body.
func (s *Service) Load(ctx context.Context) (port.Content, error) {
	posts, err := s.posts.List(ctx)
	if err != nil {
		return port.Content{}, err
	}
	pages, err := s.pages.List(ctx)
	if err != nil {
		return port.Content{}, err
	}
	c, err := s.loadSite(ctx)
	c.Posts, c.Pages = posts, pages
	return c, err
}

// Index reads the article index. A repo published before the index existed has
// none yet, so then it is built from the articles; the next publish writes it.
func (s *Service) Index(ctx context.Context) (port.Index, error) {
	idx, err := s.index.Get(ctx, port.IndexKey)
	if !errors.Is(err, port.ErrNotFound) {
		return idx, err
	}
	posts, err := s.posts.List(ctx)
	if err != nil {
		return port.Index{}, err
	}
	pages, err := s.pages.List(ctx)
	if err != nil {
		return port.Index{}, err
	}
	return port.NewIndex(port.Content{Posts: posts, Pages: pages}), nil
}

// PublishArticle commits one article change with only the files it changes. It
// reads the index, not the other articles, so it costs the same with 10 posts or
// 10,000. It rebuilds everything when there is no index or manifest yet, or when a
// page change alters the menu, which is on every page.
func (s *Service) PublishArticle(ctx context.Context, msg string, ch port.ArticleChange) error {
	idx, err := s.index.Get(ctx, port.IndexKey)
	if errors.Is(err, port.ErrNotFound) {
		return s.publishAll(ctx, msg, ch)
	}
	if err != nil {
		return err
	}
	manifest, err := s.readManifest(ctx)
	if errors.Is(err, port.ErrNotFound) || errors.Is(err, errBadManifest) {
		return s.publishAll(ctx, msg, ch)
	}
	if err != nil {
		return err
	}
	site, err := s.loadSite(ctx)
	if err != nil {
		return err
	}

	before, after := idx.Content(site), idx.Content(site)
	after.Apply(ch)

	var files []port.File
	if ch.Kind == port.PageKind {
		if menuChanged(before, after, ch.Slug) {
			return s.publishAll(ctx, msg, ch)
		}
		files, err = s.renderer.RenderPage(after, ch.Slug)
	} else {
		files, err = s.renderPosts(ctx, before, after, ch.Slug)
	}
	if err != nil {
		return err
	}
	return s.commitChange(ctx, msg, after, manifest, files, ch.File)
}

// publishAll applies ch to all the content and rebuilds the whole blog.
func (s *Service) publishAll(ctx context.Context, msg string, ch port.ArticleChange) error {
	c, err := s.Load(ctx)
	if err != nil {
		return err
	}
	c.Apply(ch)
	return s.Publish(ctx, msg, c, ch.File)
}

// renderPosts renders what a change to the post slug changes. before and after are
// the index without bodies; the post itself has its body in after.
func (s *Service) renderPosts(ctx context.Context, before, after port.Content, slug string) ([]port.File, error) {
	oldList, newList := port.Published(before.Posts), port.Published(after.Posts)
	old, wasOn := find(oldList, slug)
	cur, isOn := find(newList, slug)
	if !wasOn && !isOn {
		return nil, nil // a draft: nothing on the blog changes
	}

	// The post's page is built, or deleted when it is no longer on the blog.
	slugs := []string{slug}
	var tags []string
	if wasOn {
		tags = append(tags, old.Tags...)
	}
	if isOn {
		tags = append(tags, cur.Tags...)
	}

	// The posts next to it, before and after, link to it, so their pages change too.
	neighbors := slices.Concat(port.Neighbors(oldList, slug), port.Neighbors(newList, slug))
	slices.Sort(neighbors)
	for _, n := range slices.Compact(neighbors) {
		a, err := s.posts.Get(ctx, n)
		if errors.Is(err, port.ErrNotFound) {
			continue // the index is behind the repo; a rebuild fixes it
		}
		if err != nil {
			return nil, err
		}
		after.PutArticle(port.PostKind, a)
		slugs = append(slugs, n)
	}
	return s.renderer.RenderPosts(after, slugs, tags)
}

func find(items []port.Article, slug string) (port.Article, bool) {
	i := slices.IndexFunc(items, func(a port.Article) bool { return a.Slug == slug })
	if i < 0 {
		return port.Article{}, false
	}
	return items[i], true
}

// menuChanged reports if a change to the page slug changes the menu: the page
// shows up, goes away, or gets a new title while it is in the menu.
func menuChanged(before, after port.Content, slug string) bool {
	if !slices.Contains(after.Config.Pages, slug) || slices.Contains(port.ReservedSlugs, slug) {
		return false
	}
	title := func(c port.Content) (string, bool) {
		a, ok := c.FindArticle(port.PageKind, slug)
		return a.Title, ok && a.IsPublished()
	}
	t1, on1 := title(before)
	t2, on2 := title(after)
	return on1 != on2 || (on1 && t1 != t2)
}

// commitChange commits an article change in one commit: its markdown file, the
// index, the files built for it, and the manifest updated for them.
func (s *Service) commitChange(ctx context.Context, msg string, c port.Content, manifest []string, built []port.File, file port.File) error {
	index, err := s.index.FileFor(port.NewIndex(c))
	if err != nil {
		return err
	}

	files := []port.File{file, index}
	for _, f := range built {
		if !f.Delete {
			if !slices.Contains(manifest, f.Path) {
				manifest = append(manifest, f.Path)
			}
			files = append(files, f)
			continue
		}
		manifest = slices.DeleteFunc(manifest, func(p string) bool { return p == f.Path })
		// Only files that exist can be deleted.
		_, err := s.gh.File(ctx, f.Path)
		if errors.Is(err, port.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		files = append(files, f)
	}

	m, err := manifestFile(manifest)
	if err != nil {
		return err
	}
	return s.gh.Commit(ctx, msg, append(files, m))
}

// loadSite reads everything but the articles: the config, profile and projects.
func (s *Service) loadSite(ctx context.Context) (port.Content, error) {
	fallback := s.fallback(ctx)
	config, err := s.config.Get(ctx, port.SiteConfigKey)
	if errors.Is(err, port.ErrNotFound) {
		config, err = fallback, nil
	}
	if err != nil {
		return port.Content{}, err
	}
	profile, err := s.profile.Get(ctx, port.ProfileKey)
	if errors.Is(err, port.ErrNotFound) {
		profile, err = port.Profile{}, nil
	}
	if err != nil {
		return port.Content{}, err
	}
	projects, err := s.projects.Get(ctx, port.ProjectsKey)
	if errors.Is(err, port.ErrNotFound) {
		projects, err = port.ProjectList{}, nil
	}
	return port.Content{
		Config:   config.WithDefaults(fallback),
		Profile:  profile,
		Projects: projects,
	}, err
}

// Publish renders the whole blog and commits it with the extra files and the
// article index. Files built by the last publish but not by this one (a deleted
// post, an unused tag) are removed.
func (s *Service) Publish(ctx context.Context, msg string, c port.Content, extra ...port.File) error {
	built, err := s.renderer.Render(c)
	if err != nil {
		return err
	}

	paths := make([]string, len(built))
	for i, f := range built {
		paths[i] = f.Path
	}
	stale, err := s.staleFiles(ctx, paths)
	if err != nil {
		return err
	}
	index, err := s.index.FileFor(port.NewIndex(c))
	if err != nil {
		return err
	}
	manifest, err := manifestFile(paths)
	if err != nil {
		return err
	}

	files := slices.Concat(extra, []port.File{index}, built, stale, []port.File{manifest})
	return s.gh.Commit(ctx, msg, files)
}

var errBadManifest = errors.New("broken manifest")

// readManifest returns the files the last publish built.
func (s *Service) readManifest(ctx context.Context) ([]string, error) {
	data, err := s.gh.File(ctx, manifestPath)
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return nil, fmt.Errorf("%w: %v", errBadManifest, err)
	}
	return paths, nil
}

func manifestFile(paths []string) (port.File, error) {
	data, err := json.MarshalIndent(paths, "", "  ")
	return port.File{Path: manifestPath, Content: data}, err
}

// staleFiles returns delete changes for files the last publish built but this one doesn't.
// Only files that still exist are deleted.
func (s *Service) staleFiles(ctx context.Context, current []string) ([]port.File, error) {
	previous, err := s.readManifest(ctx)
	if errors.Is(err, port.ErrNotFound) || errors.Is(err, errBadManifest) {
		return nil, nil // a missing or broken manifest only means old files stay
	}
	if err != nil {
		return nil, err
	}

	var stale []port.File
	existing := map[string][]string{} // dir -> file paths, read once per dir
	for _, p := range previous {
		if slices.Contains(current, p) {
			continue
		}
		dir := path.Dir(p)
		if dir == "." {
			dir = ""
		}
		if _, ok := existing[dir]; !ok {
			files, err := s.gh.Dir(ctx, dir)
			if err != nil {
				return nil, err
			}
			for _, f := range files {
				existing[dir] = append(existing[dir], f.Path)
			}
		}
		if slices.Contains(existing[dir], p) {
			stale = append(stale, port.File{Path: p, Delete: true})
		}
	}
	return stale, nil
}

func retry(ctx context.Context, attempts int, wait time.Duration, fn func() error) error {
	var err error
	for range attempts {
		if err = fn(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return err
}
