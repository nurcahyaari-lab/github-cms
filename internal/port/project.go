package port

import (
	"context"
	"strings"
)

// ProjectsKey is the file name of the project list (content/projects.json).
const ProjectsKey = "projects"

// Project is one thing you built, shown on the Projects page.
type Project struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	URL         string   `json:"url"`  // live site or demo
	Repo        string   `json:"repo"` // source code
	Image       string   `json:"image"`
	Stack       []string `json:"stack"`
	Stars       int      `json:"stars"`
	// Featured projects are shown first and bigger.
	Featured bool `json:"featured"`
}

// ProjectList is every project, in the order you want them shown.
type ProjectList struct {
	Projects []Project `json:"projects"`
}

func (ProjectList) Key() string { return ProjectsKey }

// Normalize trims the text fields and drops projects without a name.
func (l *ProjectList) Normalize() {
	var out []Project
	for _, p := range l.Projects {
		p.Name = strings.TrimSpace(p.Name)
		p.Description = strings.TrimSpace(p.Description)
		p.URL = strings.TrimSpace(p.URL)
		p.Repo = strings.TrimSpace(p.Repo)
		p.Image = strings.TrimSpace(p.Image)

		var stack []string
		for _, s := range p.Stack {
			if s = strings.TrimSpace(s); s != "" {
				stack = append(stack, s)
			}
		}
		p.Stack = stack

		if p.Name != "" {
			out = append(out, p)
		}
	}
	l.Projects = out
}

// Merge adds projects that are not in the list yet (matched by repo URL), and
// refreshes the star count of the ones that are. Your own edits are kept.
func (l *ProjectList) Merge(found []Project) {
	for _, f := range found {
		i := l.indexByRepo(f.Repo)
		if i < 0 {
			l.Projects = append(l.Projects, f)
			continue
		}
		l.Projects[i].Stars = f.Stars
	}
}

func (l ProjectList) indexByRepo(repo string) int {
	for i, p := range l.Projects {
		if repo != "" && p.Repo == repo {
			return i
		}
	}
	return -1
}

// Sorted returns the projects with featured ones first, keeping your order otherwise.
func (l ProjectList) Sorted() []Project {
	var featured, rest []Project
	for _, p := range l.Projects {
		if p.Featured {
			featured = append(featured, p)
		} else {
			rest = append(rest, p)
		}
	}
	return append(featured, rest...)
}

type ProjectService interface {
	Get(ctx context.Context) (ProjectList, error)
	Update(ctx context.Context, l ProjectList) (ProjectList, error)
	// ImportFromGitHub adds your pinned repos (or your most starred ones) to the
	// saved list. It does not save it.
	ImportFromGitHub(ctx context.Context) (ProjectList, error)
}
