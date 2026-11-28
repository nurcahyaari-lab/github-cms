package blog

import (
	"bytes"
	"strings"
	"testing"
)

func renderMD(t *testing.T, src string) string {
	t.Helper()
	var out bytes.Buffer
	if err := newMarkdown().Convert([]byte(src), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestResizedImageIsRendered(t *testing.T) {
	for name, src := range map[string]string{
		"block":  `<img src="/uploads/2026/11/1.png" alt="a &quot;cat&quot;" width="480">`,
		"inline": `Look: <img src="/uploads/2026/11/1.png" alt="a &quot;cat&quot;" width="480"> here`,
	} {
		got := renderMD(t, src)
		want := `<img src="/uploads/2026/11/1.png" alt="a &#34;cat&#34;" width="480" loading="lazy">`
		if !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want it to contain %q", name, got, want)
		}
	}
}

func TestOtherRawHTMLIsOmitted(t *testing.T) {
	for _, src := range []string{
		`<script>alert(1)</script>`,
		`<img src="javascript:alert(1)">`,
		`<img src="//evil.example/x.png">`,
		`<img src="/a.png" onerror="alert(1)" width="10"><b>x</b>`,
		`Text <span onclick="x()">hi</span>`,
	} {
		got := renderMD(t, src)
		if strings.Contains(got, "alert") || strings.Contains(got, "onclick") || strings.Contains(got, "evil") || strings.Contains(got, "onerror") {
			t.Errorf("%q rendered unsafe HTML: %q", src, got)
		}
	}
}

func TestImgDropsUnknownAttributes(t *testing.T) {
	got := renderMD(t, `<img src="/a.png" onerror="alert(1)" style="x" width="abc">`)
	if want := `<img src="/a.png" alt="" loading="lazy">`; !strings.Contains(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
