package port

import "context"

// File is a file change in a commit. Delete removes the file.
type File struct {
	Path    string
	Content []byte
	Delete  bool
}

// GitHubFactory makes a GitHub client that uses a given token, for example to
// check a token before it is saved.
type GitHubFactory interface {
	ForToken(token string) GitHub
}

// GitHub is the subset of the GitHub API the app needs. It works on one repo.
type GitHub interface {
	User(ctx context.Context) (User, error)
	Repo(ctx context.Context) (Repo, error)
	CreateRepo(ctx context.Context) (Repo, error)
	File(ctx context.Context, path string) ([]byte, error)
	Dir(ctx context.Context, dir string) ([]File, error)
	Commit(ctx context.Context, msg string, files []File) error
	Pages(ctx context.Context) (Pages, error)
	// EnablePages turns on GitHub Pages, serving the root of branch.
	EnablePages(ctx context.Context, branch string) (Pages, error)
	// UpdatePages makes an existing Pages site serve the root of branch.
	UpdatePages(ctx context.Context, branch string) error
	LatestRun(ctx context.Context) (Run, error)
	// FeaturedRepos returns the user's pinned repos, or their most starred ones
	// when nothing is pinned.
	FeaturedRepos(ctx context.Context) ([]Project, error)
	DiscussionSetup
}
