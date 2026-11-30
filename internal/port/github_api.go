package port

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// Request and response bodies of the GitHub REST and GraphQL APIs.
// The GitHub adapter (internal/github) sends and reads these.

// GitHubSHA is any response that only needs the object SHA (blob, tree, commit).
type GitHubSHA struct {
	SHA string `json:"sha"`
}

// GitHubUserResponse is GET /user.
type GitHubUserResponse struct {
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
	Location  string `json:"location"`
	Company   string `json:"company"`
	Blog      string `json:"blog"`
	Twitter   string `json:"twitter_username"`
	HTMLURL   string `json:"html_url"`
}

func (u GitHubUserResponse) ToUser() User {
	return User{
		Login: u.Login, Name: u.Name, AvatarURL: u.AvatarURL, Bio: u.Bio, Location: u.Location,
		Company: u.Company, Blog: u.Blog, Twitter: u.Twitter, URL: u.HTMLURL,
	}
}

// GitHubRepoResponse is GET /repos/{owner}/{repo} and POST /user/repos.
type GitHubRepoResponse struct {
	Name          string `json:"name"`
	DefaultBranch string `json:"default_branch"`
	HTMLURL       string `json:"html_url"`
}

func (r GitHubRepoResponse) ToRepo() Repo {
	return Repo{Name: r.Name, DefaultBranch: r.DefaultBranch, URL: r.HTMLURL}
}

// GitHubCreateRepoRequest is POST /user/repos.
type GitHubCreateRepoRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// AutoInit adds a README, so the default branch exists right away.
	AutoInit bool `json:"auto_init"`
}

// GitHubGraphQLRequest is POST /graphql.
type GitHubGraphQLRequest struct {
	Query     string            `json:"query"`
	Variables map[string]string `json:"variables"`
}

// GitHubDirResponse is the GraphQL answer for the files of one folder.
type GitHubDirResponse struct {
	Data struct {
		Repository *struct {
			Object *struct {
				Entries []GitHubDirEntry `json:"entries"`
			} `json:"object"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// GitHubDirEntry is one item of a folder: a file ("blob") or a folder ("tree").
type GitHubDirEntry struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Object struct {
		Text string `json:"text"`
	} `json:"object"`
}

// IsFile reports if the entry is a file, not a folder.
func (e GitHubDirEntry) IsFile() bool { return e.Type == "blob" }

// GitHubRefResponse is GET /repos/{owner}/{repo}/git/refs/heads/{branch}.
type GitHubRefResponse struct {
	Object GitHubSHA `json:"object"`
}

// GitHubCommitResponse is GET /repos/{owner}/{repo}/git/commits/{sha}.
type GitHubCommitResponse struct {
	Tree GitHubSHA `json:"tree"`
}

// GitHubBlobRequest is POST /repos/{owner}/{repo}/git/blobs.
type GitHubBlobRequest struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

// GitHubTreeRequest is POST /repos/{owner}/{repo}/git/trees.
type GitHubTreeRequest struct {
	BaseTree string            `json:"base_tree"`
	Tree     []GitHubTreeEntry `json:"tree"`
}

// GitHubTreeEntry is one file change in a tree. Build it with one of the
// NewTreeEntry functions: GitHub needs exactly one of content or sha, and
// "sha": null to delete a file.
type GitHubTreeEntry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	// Content is a pointer so an empty file still sends "content": "".
	Content *string         `json:"content,omitempty"`
	SHA     json.RawMessage `json:"sha,omitempty"`
}

// NewTreeEntryContent writes a text file.
func NewTreeEntryContent(path, content string) GitHubTreeEntry {
	return GitHubTreeEntry{Path: path, Mode: "100644", Type: "blob", Content: &content}
}

// NewTreeEntryBlob writes a file from an uploaded blob (used for binary files).
func NewTreeEntryBlob(path, sha string) GitHubTreeEntry {
	b, _ := json.Marshal(sha)
	return GitHubTreeEntry{Path: path, Mode: "100644", Type: "blob", SHA: b}
}

// NewTreeEntryDelete deletes a file.
func NewTreeEntryDelete(path string) GitHubTreeEntry {
	return GitHubTreeEntry{Path: path, Mode: "100644", Type: "blob", SHA: json.RawMessage("null")}
}

// GitHubCommitRequest is POST /repos/{owner}/{repo}/git/commits.
type GitHubCommitRequest struct {
	Message string   `json:"message"`
	Tree    string   `json:"tree"`
	Parents []string `json:"parents"`
}

// GitHubUpdateRefRequest is PATCH /repos/{owner}/{repo}/git/refs/heads/{branch}.
type GitHubUpdateRefRequest struct {
	SHA string `json:"sha"`
}

// GitHubPagesRequest is POST and PUT /repos/{owner}/{repo}/pages.
type GitHubPagesRequest struct {
	BuildType string            `json:"build_type"`
	Source    GitHubPagesSource `json:"source"`
}

// NewBranchPagesRequest makes Pages serve the files at the root of branch, as they are.
func NewBranchPagesRequest(branch string) GitHubPagesRequest {
	return GitHubPagesRequest{BuildType: "legacy", Source: GitHubPagesSource{Branch: branch, Path: "/"}}
}

type GitHubPagesSource struct {
	Branch string `json:"branch"`
	Path   string `json:"path"`
}

// GitHubPagesResponse is GET and POST /repos/{owner}/{repo}/pages.
type GitHubPagesResponse struct {
	HTMLURL   string            `json:"html_url"`
	BuildType string            `json:"build_type"`
	Source    GitHubPagesSource `json:"source"`
}

func (p GitHubPagesResponse) ToPages() Pages {
	return Pages{URL: p.HTMLURL, BuildType: p.BuildType, Branch: p.Source.Branch, Path: p.Source.Path}
}

// GitHubRunsResponse is GET /repos/{owner}/{repo}/actions/runs.
type GitHubRunsResponse struct {
	Runs []GitHubRun `json:"workflow_runs"`
}

type GitHubRun struct {
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	HTMLURL    string    `json:"html_url"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r GitHubRun) ToRun() Run {
	return Run{Status: r.Status, Conclusion: r.Conclusion, URL: r.HTMLURL, CreatedAt: r.CreatedAt}
}

// GitHubFeaturedReposResponse is the GraphQL answer with the viewer's pinned repos
// and their most starred repos.
type GitHubFeaturedReposResponse struct {
	Data struct {
		Viewer struct {
			Pinned  struct{ Nodes []GitHubRepoNode } `json:"pinnedItems"`
			Starred struct{ Nodes []GitHubRepoNode } `json:"repositories"`
		} `json:"viewer"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// ToProjects returns the pinned repos, or the most starred ones when nothing is pinned.
func (r GitHubFeaturedReposResponse) ToProjects() []Project {
	nodes := r.Data.Viewer.Pinned.Nodes
	if len(nodes) == 0 {
		nodes = r.Data.Viewer.Starred.Nodes
	}
	projects := make([]Project, 0, len(nodes))
	for _, n := range nodes {
		projects = append(projects, n.ToProject())
	}
	return projects
}

// GitHubRepoNode is a repository in a GraphQL answer.
type GitHubRepoNode struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	URL             string `json:"url"`
	HomepageURL     string `json:"homepageUrl"`
	StargazerCount  int    `json:"stargazerCount"`
	PrimaryLanguage *struct {
		Name string `json:"name"`
	} `json:"primaryLanguage"`
	Topics struct {
		Nodes []struct {
			Topic struct {
				Name string `json:"name"`
			} `json:"topic"`
		} `json:"nodes"`
	} `json:"repositoryTopics"`
}

// ToProject uses the main language and the first topics as the tech stack.
func (n GitHubRepoNode) ToProject() Project {
	p := Project{Name: n.Name, Description: n.Description, URL: n.HomepageURL, Repo: n.URL, Stars: n.StargazerCount}
	if n.PrimaryLanguage != nil {
		p.Stack = append(p.Stack, n.PrimaryLanguage.Name)
	}
	for _, t := range n.Topics.Nodes {
		if len(p.Stack) < 4 && !strings.EqualFold(t.Topic.Name, n.PrimaryLanguageName()) {
			p.Stack = append(p.Stack, t.Topic.Name)
		}
	}
	return p
}

// PrimaryLanguageName is the main language, or "" when GitHub doesn't know it.
func (n GitHubRepoNode) PrimaryLanguageName() string {
	if n.PrimaryLanguage == nil {
		return ""
	}
	return n.PrimaryLanguage.Name
}

// GitHubUpdateRepoRequest is PATCH /repos/{owner}/{repo}.
type GitHubUpdateRepoRequest struct {
	HasDiscussions bool `json:"has_discussions"`
}

// GitHubDiscussionsResponse is the GraphQL answer with the repo ID and its
// discussion categories.
type GitHubDiscussionsResponse struct {
	Data struct {
		Repository *struct {
			ID         string `json:"id"`
			Name       string `json:"nameWithOwner"`
			Categories struct {
				Nodes []GitHubDiscussionCategory `json:"nodes"`
			} `json:"discussionCategories"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type GitHubDiscussionCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DiscussionCategories are the categories giscus may use, best first. In
// Announcements only the owner and giscus can start a discussion, which is what
// giscus recommends; General is the fallback.
var DiscussionCategories = []string{"Announcements", "General"}

// ToDiscussionTarget picks the category for giscus: the first of
// DiscussionCategories the repo has, or else its first category.
func (r GitHubDiscussionsResponse) ToDiscussionTarget() (DiscussionTarget, bool) {
	repo := r.Data.Repository
	if repo == nil || len(repo.Categories.Nodes) == 0 {
		return DiscussionTarget{}, false
	}
	cats := repo.Categories.Nodes
	pick := cats[0]
	for _, name := range DiscussionCategories {
		if i := slices.IndexFunc(cats, func(c GitHubDiscussionCategory) bool { return strings.EqualFold(c.Name, name) }); i >= 0 {
			pick = cats[i]
			break
		}
	}
	return DiscussionTarget{Repo: repo.Name, RepoID: repo.ID, Category: pick.Name, CategoryID: pick.ID}, true
}
