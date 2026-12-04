package slug

import (
	"strings"
	"testing"
)

func TestGenerateFromASCII(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"My First Blog Post", "my-first-blog-post"},
		{"Go 1.21 Released!", "go-1-21-released"},
		{"Test   Multiple   Spaces", "test-multiple-spaces"},
	}

	for _, tt := range tests {
		got := Generate(tt.input)
		if got != tt.want {
			t.Errorf("Generate(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestGenerateFromCJK(t *testing.T) {
	result := Generate("我的第一篇博客")
	if !strings.HasPrefix(result, "article-") {
		t.Errorf("CJK title should produce article- prefixed slug, got %q", result)
	}
}

func TestGenerateLowercases(t *testing.T) {
	got := Generate("UPPER CASE Title")
	if got != "upper-case-title" {
		t.Errorf("Generate should lowercase, got %q", got)
	}
}

func TestGenerateTrimsHyphens(t *testing.T) {
	got := Generate("  hello world  ")
	if strings.HasPrefix(got, "-") || strings.HasSuffix(got, "-") {
		t.Errorf("Generate should trim leading/trailing hyphens, got %q", got)
	}
}

func TestGenerateCollapseMultipleHyphens(t *testing.T) {
	got := Generate("hello!!!world")
	if strings.Contains(got, "--") {
		t.Errorf("Generate should collapse multiple hyphens, got %q", got)
	}
}

func TestGenerateEmptyString(t *testing.T) {
	got := Generate("")
	if !strings.HasPrefix(got, "article-") {
		t.Errorf("Empty string should produce fallback slug, got %q", got)
	}
}
