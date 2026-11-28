package blog

import (
	"bytes"
	"html"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const wordsPerMinute = 230

// heading is a table of contents entry.
type heading struct {
	Level int
	Text  string
	ID    string
}

func newMarkdown() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
				highlighting.WithWrapperRenderer(codeBlockWrapper),
			),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		// Before goldmark's own HTML renderer (priority 1000), so resized images show.
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(imgRenderer{}, 100))),
	)
}

// codeBlockWrapper puts a title bar with the language and a copy button above each code block.
func codeBlockWrapper(w util.BufWriter, ctx highlighting.CodeBlockContext, entering bool) {
	if !entering {
		w.WriteString("</div>\n")
		return
	}
	lang := "text"
	if l, ok := ctx.Language(); ok {
		lang = string(l)
	}
	w.WriteString(`<div class="code-block"><div class="code-title"><span>` + html.EscapeString(lang) +
		`</span><button type="button" class="copy" hidden>Copy</button></div>` + "\n")
}

// renderMarkdown returns the HTML, the h2/h3 headings and the reading time in minutes.
func (r *Renderer) renderMarkdown(src string) (string, []heading, int, error) {
	source := []byte(src)
	doc := r.md.Parser().Parse(text.NewReader(source))

	var toc []heading
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if entering && ok && (h.Level == 2 || h.Level == 3) {
			id, _ := h.AttributeString("id")
			idBytes, _ := id.([]byte)
			toc = append(toc, heading{Level: h.Level, Text: plainText(h, source), ID: string(idBytes)})
		}
		return ast.WalkContinue, nil
	})

	var out bytes.Buffer
	if err := r.md.Renderer().Render(&out, source, doc); err != nil {
		return "", nil, 0, err
	}
	minutes := max(1, (len(strings.Fields(src))+wordsPerMinute/2)/wordsPerMinute)
	return out.String(), toc, minutes, nil
}

// plainText returns the text inside a node, without markup.
func plainText(n ast.Node, src []byte) string {
	var b strings.Builder
	ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := c.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(src))
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}
