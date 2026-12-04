package markdown

import (
	"strings"

	"golang.org/x/net/html"
)

// SummaryFromHTML extracts visible text and limits Unicode characters, not bytes.
func SummaryFromHTML(source string, limit int) string {
	if limit <= 0 {
		return ""
	}
	doc, err := html.Parse(strings.NewReader(source))
	if err != nil {
		return ""
	}
	var text strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && (node.Data == "script" || node.Data == "style") {
			return
		}
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if node.Type == html.ElementNode {
			switch node.Data {
			case "p", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li", "pre", "blockquote", "td", "th", "tr":
				text.WriteByte(' ')
			}
		}
	}
	walk(doc)
	runes := []rune(strings.Join(strings.Fields(text.String()), " "))
	if len(runes) > limit {
		runes = runes[:limit]
	}
	return string(runes)
}
