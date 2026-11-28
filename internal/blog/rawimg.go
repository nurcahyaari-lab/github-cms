package blog

import (
	"bytes"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// imgRenderer renders raw <img> tags in markdown, which the editor writes for
// resized images: <img src="..." alt="..." width="480">. Only src, alt and width are
// kept, and src must be a web or site path. Any other raw HTML is left out, the same as
// goldmark does without its unsafe option.
type imgRenderer struct{}

var (
	imgTag  = regexp.MustCompile(`(?is)^\s*<img\s([^<>]*?)/?>\s*$`)
	imgAttr = regexp.MustCompile(`(?is)([a-z]+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

func (imgRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindRawHTML, renderRawHTML)
	reg.Register(ast.KindHTMLBlock, renderHTMLBlock)
}

func renderRawHTML(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	var raw bytes.Buffer
	segs := node.(*ast.RawHTML).Segments
	for i := 0; i < segs.Len(); i++ {
		seg := segs.At(i)
		raw.Write(seg.Value(source))
	}
	writeImgOrOmit(w, raw.Bytes())
	return ast.WalkSkipChildren, nil
}

func renderHTMLBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.HTMLBlock)
	var raw bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		raw.Write(line.Value(source))
	}
	if n.HasClosure() {
		raw.Write(n.ClosureLine.Value(source))
	}
	writeImgOrOmit(w, raw.Bytes())
	w.WriteByte('\n')
	return ast.WalkContinue, nil
}

func writeImgOrOmit(w util.BufWriter, raw []byte) {
	img, ok := cleanImg(raw)
	if !ok {
		w.WriteString("<!-- raw HTML omitted -->")
		return
	}
	w.WriteString(img)
}

// cleanImg rebuilds an <img> tag with only safe attributes. It reports false when
// raw is not exactly one <img> tag with a usable src.
func cleanImg(raw []byte) (string, bool) {
	m := imgTag.FindSubmatch(raw)
	if m == nil {
		return "", false
	}
	attrs := map[string]string{}
	for _, a := range imgAttr.FindAllSubmatch(m[1], -1) {
		attrs[strings.ToLower(string(a[1]))] = html.UnescapeString(string(a[2]) + string(a[3]))
	}

	src := strings.TrimSpace(attrs["src"])
	if !safeSrc(src) {
		return "", false
	}
	out := `<img src="` + html.EscapeString(src) + `" alt="` + html.EscapeString(attrs["alt"]) + `"`
	if w, err := strconv.Atoi(strings.TrimSpace(attrs["width"])); err == nil && w > 0 && w <= 4000 {
		out += ` width="` + strconv.Itoa(w) + `"`
	}
	return out + ` loading="lazy">`, true
}

// safeSrc allows http(s) URLs and site paths like /uploads/a.png, never javascript: or data:.
func safeSrc(src string) bool {
	lower := strings.ToLower(src)
	switch {
	case strings.HasPrefix(lower, "https://"), strings.HasPrefix(lower, "http://"):
		return true
	case strings.HasPrefix(src, "/") && !strings.HasPrefix(src, "//"):
		return true
	}
	return false
}
