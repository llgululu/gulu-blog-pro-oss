package markdown

import (
	"bytes"
	"html"
	"net/url"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var kindVideo = ast.NewNodeKind("Video")

type videoBlock struct {
	ast.BaseBlock
	source string
}

func (n *videoBlock) Kind() ast.NodeKind            { return kindVideo }
func (n *videoBlock) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type videoExtension struct{}

func safeVideoURL(source string) bool {
	if source == "" || strings.ContainsFunc(source, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\\' }) {
		return false
	}
	if strings.HasPrefix(source, "/") && !strings.HasPrefix(source, "//") {
		return true
	}
	parsed, err := url.Parse(source)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Hostname() != "" && parsed.User == nil
}
func (videoExtension) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	var blocks []*ast.FencedCodeBlock
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if block, ok := node.(*ast.FencedCodeBlock); entering && ok && bytes.Equal(block.Language(reader.Source()), []byte("video")) {
			// Match the complete info string, as the browser renderer does.
			if block.Info != nil && strings.TrimSpace(string(block.Info.Text(reader.Source()))) == "video" {
				blocks = append(blocks, block)
			}
		}
		return ast.WalkContinue, nil
	})
	for _, block := range blocks {
		var body strings.Builder
		for i := 0; i < block.Lines().Len(); i++ {
			line := block.Lines().At(i)
			body.Write(line.Value(reader.Source()))
		}
		source := strings.TrimSpace(body.String())
		if safeVideoURL(source) {
			block.Parent().ReplaceChild(block.Parent(), block, &videoBlock{source: source})
		}
	}
}
func (videoExtension) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindVideo, func(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			source := html.EscapeString(node.(*videoBlock).source)
			_, err := w.WriteString(`<div class="md-video"><video src="` + source + `" controls playsinline preload="metadata" aria-label="文章视频">浏览器无法播放此视频。</video></div>` + "\n")
			return ast.WalkSkipChildren, err
		}
		return ast.WalkContinue, nil
	})
}
