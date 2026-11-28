package port

import (
	"context"
	"strings"
)

// ProfileKey is the file name of the profile (content/profile.json).
const ProfileKey = "profile"

// Profile is the personal information shown on the About page.
type Profile struct {
	Name       string       `json:"name"`
	Headline   string       `json:"headline"` // e.g. "Backend engineer at Acme"
	Avatar     string       `json:"avatar"`
	Location   string       `json:"location"`
	Email      string       `json:"email"`
	Bio        string       `json:"bio"` // markdown
	Links      []Link       `json:"links"`
	Skills     []string     `json:"skills"`
	Experience []Experience `json:"experience"`
	Education  []Education  `json:"education"`
}

func (Profile) Key() string { return ProfileKey }

// Normalize trims the text fields and drops empty links, skills and list entries.
func (p *Profile) Normalize() {
	keys := []*string{
		&p.Name,
		&p.Headline,
		&p.Avatar,
		&p.Location,
		&p.Email,
		&p.Bio,
	}
	for _, v := range keys {
		*v = strings.TrimSpace(*v)
	}

	var links []Link
	for _, l := range p.Links {
		if l.Label, l.URL = strings.TrimSpace(l.Label), strings.TrimSpace(l.URL); l.URL != "" {
			links = append(links, l)
		}
	}
	p.Links = links

	var skills []string
	for _, s := range p.Skills {
		if s = strings.TrimSpace(s); s != "" {
			skills = append(skills, s)
		}
	}
	p.Skills = skills

	var jobs []Experience
	for _, e := range p.Experience {
		if !e.IsEmpty() {
			jobs = append(jobs, e)
		}
	}
	p.Experience = jobs

	var schools []Education
	for _, e := range p.Education {
		if !e.IsEmpty() {
			schools = append(schools, e)
		}
	}
	p.Education = schools
}

// FillFromUser fills the empty fields with the user's public GitHub profile.
// Fields that already have a value are kept.
func (p *Profile) FillFromUser(u User) {
	fill := func(v *string, from string) {
		if *v == "" {
			*v = strings.TrimSpace(from)
		}
	}
	fill(&p.Name, u.Name)
	fill(&p.Name, u.Login)
	fill(&p.Avatar, u.AvatarURL)
	fill(&p.Location, u.Location)
	fill(&p.Bio, u.Bio)
	if u.Company != "" {
		fill(&p.Headline, "Works at "+strings.TrimPrefix(u.Company, "@"))
	}

	p.AddLink("GitHub", u.URL)
	if u.Blog != "" && !strings.HasPrefix(u.Blog, "http") {
		u.Blog = "https://" + u.Blog
	}
	p.AddLink("Website", u.Blog)
	if u.Twitter != "" {
		p.AddLink("X", "https://x.com/"+u.Twitter)
	}
}

// AddLink adds a link, unless the URL is empty or already there.
func (p *Profile) AddLink(label, url string) {
	if url == "" {
		return
	}
	for _, l := range p.Links {
		if l.URL == url {
			return
		}
	}
	p.Links = append(p.Links, Link{Label: label, URL: url})
}

type Experience struct {
	Role        string `json:"role"`
	Company     string `json:"company"`
	Period      string `json:"period"` // free text, e.g. "2022 – now"
	Description string `json:"description"`
}

// IsEmpty reports if the entry has no role and no company.
func (e Experience) IsEmpty() bool {
	return strings.TrimSpace(e.Role+e.Company) == ""
}

type Education struct {
	School string `json:"school"`
	Degree string `json:"degree"`
	Period string `json:"period"`
}

// IsEmpty reports if the entry has no school and no degree.
func (e Education) IsEmpty() bool {
	return strings.TrimSpace(e.School+e.Degree) == ""
}

type ProfileService interface {
	Get(ctx context.Context) (Profile, error)
	Update(ctx context.Context, p Profile) (Profile, error)
	// ImportFromGitHub returns the profile with empty fields filled from the
	// GitHub account. It does not save it.
	ImportFromGitHub(ctx context.Context) (Profile, error)
}
