package project

import (
	"context"
	"testing"

	"github.com/nurcahyaari/github-cms/internal/fake"
	"github.com/nurcahyaari/github-cms/internal/port"
)

type fakeGitHub struct{ port.GitHub }

func (fakeGitHub) FeaturedRepos(context.Context) ([]port.Project, error) {
	return []port.Project{
		{Name: "golang-starter", Repo: "https://github.com/me/golang-starter", Stars: 310},
		{Name: "kite", Repo: "https://github.com/me/kite", Stars: 3},
	}, nil
}

func TestImportKeepsEditsAndAddsNewRepos(t *testing.T) {
	saved := port.ProjectList{Projects: []port.Project{
		{Name: "Go Starter", Description: "My words", Repo: "https://github.com/me/golang-starter", Stars: 300, Featured: true},
	}}
	s := NewService(fake.NewRepo(saved), &fake.Publisher{}, fakeGitHub{})

	l, err := s.ImportFromGitHub(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Projects) != 2 {
		t.Fatalf("projects = %+v", l.Projects)
	}
	first := l.Projects[0]
	if first.Name != "Go Starter" || first.Description != "My words" || !first.Featured || first.Stars != 310 {
		t.Fatalf("edited project changed: %+v", first)
	}
}

func TestUpdateDropsUnnamedAndPublishes(t *testing.T) {
	site := &fake.Publisher{}
	s := NewService(fake.NewRepo[port.ProjectList](), site, fakeGitHub{})
	_, err := s.Update(context.Background(), port.ProjectList{Projects: []port.Project{
		{Name: " kite ", Stack: []string{"Go", " "}},
		{Name: "  "},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := site.Content.Projects.Projects
	if len(got) != 1 || got[0].Name != "kite" || len(got[0].Stack) != 1 || site.Msgs[0] != "Update projects" {
		t.Fatalf("published %+v, msgs %v", got, site.Msgs)
	}
}
