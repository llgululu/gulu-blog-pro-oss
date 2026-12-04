package markdown

import (
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
	),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(videoExtension{}, 100))),
	goldmark.WithRendererOptions(
		renderer.WithNodeRenderers(util.Prioritized(videoExtension{}, 100)),
		html.WithHardWraps(),
		html.WithXHTML(),
	),
)

// ToHTML converts markdown string to HTML.
func ToHTML(source string) (string, error) {
	var buf strings.Builder
	if err := md.Convert([]byte(source), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
