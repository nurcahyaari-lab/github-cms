package slug

import "testing"

func TestMake(t *testing.T) {
	cases := map[string]string{
		"Hello, World!":       "hello-world",
		"  Go 1.27 generics ": "go-1-27-generics",
		"already-a-slug":      "already-a-slug",
		"!!!":                 "",
	}
	for in, want := range cases {
		if got := Make(in); got != want {
			t.Errorf("Make(%q) = %q, want %q", in, got, want)
		}
	}
}
