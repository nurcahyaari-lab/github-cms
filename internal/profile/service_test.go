package profile

import (
	"context"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
)

type fakeGitHub struct{ port.GitHub }

func (fakeGitHub) User(context.Context) (port.User, error) {
	return port.User{Login: "me", Name: "Me Myself", AvatarURL: "https://a/me.png", Bio: "I write Go.",
		Company: "@acme", Blog: "me.dev", URL: "https://github.com/me"}, nil
}

func TestImportKeepsSavedFields(t *testing.T) {
	saved := port.Profile{Name: "Custom Name"}
	s := NewService(fake.NewRepo(saved), &fake.Publisher{}, fakeGitHub{})

	p, err := s.ImportFromGitHub(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Custom Name" || p.Bio != "I write Go." || p.Headline != "Works at acme" || p.Avatar == "" {
		t.Fatalf("got %+v", p)
	}
	if len(p.Links) != 2 || p.Links[1].URL != "https://me.dev" {
		t.Fatalf("links = %+v", p.Links)
	}
}

func TestUpdateCleansAndPublishes(t *testing.T) {
	site := &fake.Publisher{}
	s := NewService(fake.NewRepo[port.Profile](), site, fakeGitHub{})

	_, err := s.Update(context.Background(), port.Profile{
		Name:       "  Me ",
		Skills:     []string{"Go", " "},
		Links:      []port.Link{{Label: "Empty"}},
		Experience: []port.Experience{{Role: "Engineer"}, {}},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := site.Content.Profile
	if p.Name != "Me" || len(p.Skills) != 1 || len(p.Links) != 0 || len(p.Experience) != 1 {
		t.Fatalf("profile = %+v", p)
	}
	if site.Msgs[0] != "Update profile" {
		t.Fatalf("msgs = %v", site.Msgs)
	}
}
