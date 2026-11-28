package httptransport

import (
	"time"

	"github.com/nurcahyaari/github-cms/internal/port"
)

type RepoResponse struct {
	Name          string `json:"name"`
	DefaultBranch string `json:"default_branch"`
	URL           string `json:"url"`
}

type PagesResponse struct {
	URL       string `json:"url"`
	BuildType string `json:"build_type"`
	Branch    string `json:"branch"`
}

type RunResponse struct {
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	URL        string    `json:"url"`
	CreatedAt  time.Time `json:"created_at"`
}

type SiteStatusResponse struct {
	Repo        *RepoResponse  `json:"repo"`
	Pages       *PagesResponse `json:"pages"`
	LastRun     *RunResponse   `json:"last_run"`
	Provisioned bool           `json:"provisioned"`
}

func newSiteStatusResponse(st port.SiteStatus) SiteStatusResponse {
	res := SiteStatusResponse{Provisioned: st.Provisioned}
	if st.Repo != nil {
		res.Repo = &RepoResponse{Name: st.Repo.Name, DefaultBranch: st.Repo.DefaultBranch, URL: st.Repo.URL}
	}
	if st.Pages != nil {
		res.Pages = &PagesResponse{URL: st.Pages.URL, BuildType: st.Pages.BuildType, Branch: st.Pages.Branch}
	}
	if st.LastRun != nil {
		r := st.LastRun
		res.LastRun = &RunResponse{Status: r.Status, Conclusion: r.Conclusion, URL: r.URL, CreatedAt: r.CreatedAt}
	}
	return res
}

// The site config is sent as is: its JSON is also the config.json file format.
