// Package markdown ngubah isi tulisan jadi HTML, plus daftar isi dan teks polosnya.
package markdown

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Heading struct {
	ID, Text string
	Depth    int // 0 buat judul bagian paling besar
}

type Document struct {
	HTML     template.HTML
	Headings []Heading
	Plain    string
}

const maxDepth = 2

// indentedParagraphs nerima baris yang diawali banyak spasi. Tanpa ini isinya kebuang,
// karena parser blok kode dari indentasi nggak dipakai.
type indentedParagraphs struct{ parser.BlockParser }

func (indentedParagraphs) CanAcceptIndentedLine() bool { return true }

// Parser-nya dipilih satu-satu. Yang sengaja nggak dipakai:
//   - blok kode dari indentasi, karena tulisan lama ada yang diawali spasi
//   - HTML mentah, jadi "<b>" tampil apa adanya dan nggak bisa nyisipin script
var md = goldmark.New(
	goldmark.WithParser(parser.NewParser(
		parser.WithBlockParsers(
			util.Prioritized(parser.NewThematicBreakParser(), 200),
			util.Prioritized(parser.NewListParser(), 300),
			util.Prioritized(parser.NewListItemParser(), 400),
			util.Prioritized(parser.NewATXHeadingParser(), 600),
			util.Prioritized(parser.NewFencedCodeBlockParser(), 700),
			util.Prioritized(parser.NewBlockquoteParser(), 800),
			util.Prioritized(indentedParagraphs{parser.NewParagraphParser()}, 1000),
		),
		parser.WithInlineParsers(
			util.Prioritized(parser.NewCodeSpanParser(), 100),
			util.Prioritized(parser.NewLinkParser(), 200),
			util.Prioritized(parser.NewAutoLinkParser(), 300),
			util.Prioritized(parser.NewEmphasisParser(), 500),
		),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
	)),
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(html.WithHardWraps()), // enter sekali tetap jadi baris baru
)

func Render(content string) (Document, error) {
	source := []byte(content)
	root := md.Parser().Parse(text.NewReader(source))

	var doc Document
	top := 6
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		id := fmt.Sprintf("bagian-%d", len(doc.Headings)+1)
		h.SetAttributeString("id", []byte(id))
		doc.Headings = append(doc.Headings, Heading{ID: id, Text: plainText(h, source), Depth: h.Level})
		top = min(top, h.Level)
		h.Level = min(h.Level+1, 6) // h1 udah dipakai judul tulisan
		return ast.WalkContinue, nil
	})
	for i := range doc.Headings {
		doc.Headings[i].Depth = min(doc.Headings[i].Depth-top, maxDepth)
	}
	doc.Plain = plainText(root, source)

	var out bytes.Buffer
	if err := md.Renderer().Render(&out, source, root); err != nil {
		return Document{}, err
	}
	doc.HTML = template.HTML(out.String())
	return doc, nil
}

func plainText(root ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if n.Type() == ast.TypeBlock {
			b.WriteByte(' ')
		}
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Text:
			b.Write(util.UnescapePunctuations(n.Segment.Value(source)))
			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.AutoLink:
			b.Write(n.Label(source))
		case *ast.FencedCodeBlock:
			for i := range n.Lines().Len() {
				line := n.Lines().At(i)
				b.Write(line.Value(source))
			}
		}
		return ast.WalkContinue, nil
	})
	return strings.Join(strings.Fields(b.String()), " ")
}
