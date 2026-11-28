package frontmatter

import (
	"testing"
	"time"
)

type meta struct {
	Title string    `yaml:"title"`
	Tags  []string  `yaml:"tags,omitempty"`
	Date  time.Time `yaml:"date"`
}

func TestRoundTrip(t *testing.T) {
	in := meta{Title: "Hello", Tags: []string{"go"}, Date: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	data, err := Marshal(in, "# Hi\n\nBody text.")
	if err != nil {
		t.Fatal(err)
	}

	var out meta
	body, err := Unmarshal(data, &out)
	if err != nil {
		t.Fatal(err)
	}
	if out.Title != in.Title || !out.Date.Equal(in.Date) || len(out.Tags) != 1 {
		t.Fatalf("meta = %+v, want %+v", out, in)
	}
	if body != "# Hi\n\nBody text.\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestNoFrontMatter(t *testing.T) {
	var m meta
	body, err := Unmarshal([]byte("just text"), &m)
	if err != nil || body != "just text" {
		t.Fatalf("body = %q, err = %v", body, err)
	}
}

func TestEmptyFrontMatter(t *testing.T) {
	var m meta
	body, err := Unmarshal([]byte("---\n---\nbody"), &m)
	if err != nil || body != "body" {
		t.Fatalf("body = %q, err = %v", body, err)
	}
}

func TestNotClosed(t *testing.T) {
	var m meta
	if _, err := Unmarshal([]byte("---\ntitle: x\n"), &m); err == nil {
		t.Fatal("want error")
	}
}
