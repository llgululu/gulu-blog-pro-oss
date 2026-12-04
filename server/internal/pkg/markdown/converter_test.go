package markdown

import (
	"strings"
	"testing"
)

func TestToHTML_Heading(t *testing.T) {
	html, err := ToHTML("# Hello")
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if !strings.Contains(html, "<h1") && !strings.Contains(html, "Hello") {
		t.Errorf("Expected h1 heading, got %q", html)
	}
}

func TestToHTML_Paragraph(t *testing.T) {
	html, err := ToHTML("Hello **world**")
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if !strings.Contains(html, "<strong>world</strong>") {
		t.Errorf("Expected bold text, got %q", html)
	}
}

func TestToHTML_Link(t *testing.T) {
	html, err := ToHTML("[click here](https://example.com)")
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if !strings.Contains(html, `href="https://example.com"`) {
		t.Errorf("Expected link, got %q", html)
	}
}

func TestToHTML_CodeBlock(t *testing.T) {
	input := "```go\nfmt.Println(\"hello\")\n```"
	html, err := ToHTML(input)
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if !strings.Contains(html, "<code") {
		t.Errorf("Expected code block, got %q", html)
	}
}

func TestToHTML_Table(t *testing.T) {
	input := "| A | B |\n|---|---|\n| 1 | 2 |"
	html, err := ToHTML(input)
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if !strings.Contains(html, "<table") {
		t.Errorf("Expected table, got %q", html)
	}
}

func TestToHTML_EmptyInput(t *testing.T) {
	html, err := ToHTML("")
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if html != "" {
		t.Errorf("Empty input should produce empty output, got %q", html)
	}
}

func TestToHTML_List(t *testing.T) {
	input := "- item1\n- item2\n- item3"
	html, err := ToHTML(input)
	if err != nil {
		t.Fatalf("ToHTML failed: %v", err)
	}
	if !strings.Contains(html, "<ul") || !strings.Contains(html, "<li") {
		t.Errorf("Expected unordered list, got %q", html)
	}
}
