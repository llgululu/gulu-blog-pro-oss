package markdown

import (
	"strings"
	"testing"
)

func TestVideoBlocks(t *testing.T) {
	for _, source := range []string{"/uploads/demo.mp4", "https://cdn.example.com/play?token=a&expires=42"} {
		output, err := ToHTML("```video\n" + source + "\n```")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"<video", "controls", "playsinline", `preload="metadata"`, strings.ReplaceAll(source, "&", "&amp;")} {
			if !strings.Contains(output, want) {
				t.Errorf("missing %q in %s", want, output)
			}
		}
		if strings.Contains(output, "<a ") {
			t.Errorf("video block should not render an extra link: %s", output)
		}
	}
}
func TestUnsafeVideoBlocks(t *testing.T) {
	for _, source := range []string{"javascript:alert(1)", "data:video/mp4,x", "//evil.example/a.mp4", `/\evil.example/a.mp4`, "https://", "https://user:pass@example.com/a.mp4", "https://example.com/a.mp4\nhttps://evil.example/b.mp4"} {
		output, err := ToHTML("```video\n" + source + "\n```")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(output, "<video") {
			t.Errorf("unsafe source rendered: %s", source)
		}
	}
}
