// Package github talks to the GitHub REST and GraphQL APIs.
package github

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"time"
	"unicode/utf8"

	"github.com/nurcahyaari/github-cms/internal/port"
)

const apiURL = "https://api.github.com"

// Client implements port.GitHub for one repo. With no owner, it works on the
// blog repo of the user in the context (see port.WithOwner).
type Client struct {
	http   *http.Client
	base   string
	tokens port.TokenSource
	owner  string
	repo   string
}

// New makes a client for the repo owner/repo that calls GitHub with the token from tokens.
// An empty owner means the blog repo of the user in the context.
func New(tokens port.TokenSource, owner, repo string) *Client {
	return &Client{
		http:   &http.Client{Timeout: 30 * time.Second},
		base:   apiURL,
		tokens: tokens,
		owner:  owner,
		repo:   repo,
	}
}

// Factory implements port.GitHubFactory: it makes clients for the blog repo of
// the user in the context.
type Factory struct{}

func NewFactory() *Factory {
	return &Factory{}
}

func (f *Factory) ForToken(t string) port.GitHub {
	return New(staticToken(t), "", "")
}

// staticToken always gives the same token.
type staticToken string

func (t staticToken) Token(context.Context) (string, error) { return string(t), nil }

// target returns the repo the client works on.
func (c *Client) target(ctx context.Context) (owner, repo string) {
	if c.owner != "" {
		return c.owner, c.repo
	}
	owner = port.OwnerFrom(ctx)
	return owner, port.BlogRepo(owner)
}

func (c *Client) repoPath(ctx context.Context, p string) string {
	owner, repo := c.target(ctx)
	return "/repos/" + owner + "/" + repo + p
}

// send makes a request. Any status >= 300 becomes an error.
func (c *Client) send(ctx context.Context, method, p string, body any, accept string) (*http.Response, error) {
	token, err := c.tokens.Token(ctx)
	if err != nil {
		return nil, err
	}

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.base+p, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", accept)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 300 {
		return res, nil
	}

	defer res.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	switch res.StatusCode {
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: %s %s", port.ErrNotFound, method, p)
	case http.StatusUnauthorized:
		return nil, port.ErrUnauthenticated
	}
	return nil, fmt.Errorf("github: %s %s: %d %s", method, p, res.StatusCode, msg)
}

// do sends a JSON request and decodes the JSON response into T.
func do[T any](ctx context.Context, c *Client, method, p string, body any) (T, error) {
	var out T
	res, err := c.send(ctx, method, p, body, "application/vnd.github+json")
	if err != nil {
		return out, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent {
		return out, nil
	}
	err = json.NewDecoder(res.Body).Decode(&out)
	return out, err
}

func (c *Client) User(ctx context.Context) (port.User, error) {
	u, err := do[port.GitHubUserResponse](ctx, c, http.MethodGet, "/user", nil)
	return u.ToUser(), err
}

func (c *Client) Repo(ctx context.Context) (port.Repo, error) {
	r, err := do[port.GitHubRepoResponse](ctx, c, http.MethodGet, c.repoPath(ctx, ""), nil)
	return r.ToRepo(), err
}

func (c *Client) CreateRepo(ctx context.Context) (port.Repo, error) {
	_, repo := c.target(ctx)
	r, err := do[port.GitHubRepoResponse](ctx, c, http.MethodPost, "/user/repos", port.GitHubCreateRepoRequest{
		Name:        repo,
		Description: "My blog, managed by GitHub CMS",
		AutoInit:    true,
	})
	return r.ToRepo(), err
}

func (c *Client) File(ctx context.Context, p string) ([]byte, error) {
	res, err := c.send(ctx, http.MethodGet, c.repoPath(ctx, "/contents/"+p), nil, "application/vnd.github.raw+json")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(res.Body)
}

const dirQuery = `query($owner: String!, $name: String!, $expr: String!) {
  repository(owner: $owner, name: $name) {
    object(expression: $expr) {
      ... on Tree { entries { name type object { ... on Blob { text } } } }
    }
  }
}`

// Dir returns every file in dir with its content, in one GraphQL call.
// A missing dir returns no files.
func (c *Client) Dir(ctx context.Context, dir string) ([]port.File, error) {
	owner, repo := c.target(ctx)
	res, err := do[port.GitHubDirResponse](ctx, c, http.MethodPost, "/graphql", port.GitHubGraphQLRequest{
		Query:     dirQuery,
		Variables: map[string]string{"owner": owner, "name": repo, "expr": "HEAD:" + dir},
	})
	switch {
	case err != nil:
		return nil, err
	case res.Data.Repository == nil:
		return nil, fmt.Errorf("%w: repo %s/%s", port.ErrNotFound, owner, repo)
	case len(res.Errors) > 0:
		return nil, fmt.Errorf("github: %s", res.Errors[0].Message)
	case res.Data.Repository.Object == nil:
		return nil, nil
	}

	var files []port.File
	for _, e := range res.Data.Repository.Object.Entries {
		if e.IsFile() {
			files = append(files, port.File{Path: path.Join(dir, e.Name), Content: []byte(e.Object.Text)})
		}
	}
	return files, nil
}

// Commit writes all file changes in a single commit on the default branch.
func (c *Client) Commit(ctx context.Context, msg string, files []port.File) error {
	repo, err := c.Repo(ctx)
	if err != nil {
		return err
	}
	refPath := c.repoPath(ctx, "/git/refs/heads/"+repo.DefaultBranch)

	head, err := do[port.GitHubRefResponse](ctx, c, http.MethodGet, refPath, nil)
	if err != nil {
		return err
	}
	parent, err := do[port.GitHubCommitResponse](ctx, c, http.MethodGet, c.repoPath(ctx, "/git/commits/"+head.Object.SHA), nil)
	if err != nil {
		return err
	}

	entries := make([]port.GitHubTreeEntry, 0, len(files))
	for _, f := range files {
		entry, err := c.treeEntry(ctx, f)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}

	tree, err := do[port.GitHubSHA](ctx, c, http.MethodPost, c.repoPath(ctx, "/git/trees"), port.GitHubTreeRequest{
		BaseTree: parent.Tree.SHA,
		Tree:     entries,
	})
	if err != nil {
		return err
	}
	commit, err := do[port.GitHubSHA](ctx, c, http.MethodPost, c.repoPath(ctx, "/git/commits"), port.GitHubCommitRequest{
		Message: msg,
		Tree:    tree.SHA,
		Parents: []string{head.Object.SHA},
	})
	if err != nil {
		return err
	}
	_, err = do[port.GitHubSHA](ctx, c, http.MethodPatch, refPath, port.GitHubUpdateRefRequest{SHA: commit.SHA})
	return err
}

// treeEntry turns a file change into a tree entry. Text goes inline; binary files
// (like PNG icons) are uploaded as a blob first.
func (c *Client) treeEntry(ctx context.Context, f port.File) (port.GitHubTreeEntry, error) {
	switch {
	case f.Delete:
		return port.NewTreeEntryDelete(f.Path), nil
	case utf8.Valid(f.Content):
		return port.NewTreeEntryContent(f.Path, string(f.Content)), nil
	}
	blob, err := do[port.GitHubSHA](ctx, c, http.MethodPost, c.repoPath(ctx, "/git/blobs"), port.GitHubBlobRequest{
		Content:  base64.StdEncoding.EncodeToString(f.Content),
		Encoding: "base64",
	})
	return port.NewTreeEntryBlob(f.Path, blob.SHA), err
}

func (c *Client) Pages(ctx context.Context) (port.Pages, error) {
	p, err := do[port.GitHubPagesResponse](ctx, c, http.MethodGet, c.repoPath(ctx, "/pages"), nil)
	return p.ToPages(), err
}

func (c *Client) EnablePages(ctx context.Context, branch string) (port.Pages, error) {
	p, err := do[port.GitHubPagesResponse](ctx, c, http.MethodPost, c.repoPath(ctx, "/pages"), port.NewBranchPagesRequest(branch))
	return p.ToPages(), err
}

func (c *Client) UpdatePages(ctx context.Context, branch string) error {
	_, err := do[struct{}](ctx, c, http.MethodPut, c.repoPath(ctx, "/pages"), port.NewBranchPagesRequest(branch))
	return err
}

func (c *Client) LatestRun(ctx context.Context) (port.Run, error) {
	res, err := do[port.GitHubRunsResponse](ctx, c, http.MethodGet, c.repoPath(ctx, "/actions/runs?per_page=1"), nil)
	if err != nil {
		return port.Run{}, err
	}
	if len(res.Runs) == 0 {
		return port.Run{}, fmt.Errorf("%w: no workflow runs", port.ErrNotFound)
	}
	return res.Runs[0].ToRun(), nil
}

const featuredReposQuery = `query {
  viewer {
    pinnedItems(first: 6, types: REPOSITORY) { nodes { ...repo } }
    repositories(first: 6, isFork: false, privacy: PUBLIC, ownerAffiliations: OWNER,
      orderBy: {field: STARGAZERS, direction: DESC}) { nodes { ...repo } }
  }
}
fragment repo on Repository {
  name description url homepageUrl stargazerCount
  primaryLanguage { name }
  repositoryTopics(first: 4) { nodes { topic { name } } }
}`

func (c *Client) FeaturedRepos(ctx context.Context) ([]port.Project, error) {
	res, err := do[port.GitHubFeaturedReposResponse](ctx, c, http.MethodPost, "/graphql", port.GitHubGraphQLRequest{Query: featuredReposQuery})
	if err != nil {
		return nil, err
	}
	if len(res.Errors) > 0 {
		return nil, fmt.Errorf("github: %s", res.Errors[0].Message)
	}
	return res.ToProjects(), nil
}

const discussionsQuery = `query($owner: String!, $name: String!) {
  repository(owner: $owner, name: $name) {
    id nameWithOwner
    discussionCategories(first: 25) { nodes { id name } }
  }
}`

// SetupDiscussions turns on GitHub Discussions for the repo and returns the repo
// and category giscus should use.
func (c *Client) SetupDiscussions(ctx context.Context) (port.DiscussionTarget, error) {
	if _, err := do[struct{}](ctx, c, http.MethodPatch, c.repoPath(ctx, ""), port.GitHubUpdateRepoRequest{HasDiscussions: true}); err != nil {
		return port.DiscussionTarget{}, err
	}
	owner, repo := c.target(ctx)
	res, err := do[port.GitHubDiscussionsResponse](ctx, c, http.MethodPost, "/graphql", port.GitHubGraphQLRequest{
		Query:     discussionsQuery,
		Variables: map[string]string{"owner": owner, "name": repo},
	})
	switch {
	case err != nil:
		return port.DiscussionTarget{}, err
	case len(res.Errors) > 0:
		return port.DiscussionTarget{}, fmt.Errorf("github: %s", res.Errors[0].Message)
	}
	t, ok := res.ToDiscussionTarget()
	if !ok {
		// GitHub adds the default categories a moment after Discussions turn on.
		return t, errors.New("GitHub Discussions has no categories yet. Try again in a minute")
	}
	return t, nil
}
