package slug

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9\p{Han}\p{Hiragana}\p{Katakana}]+`)

// Generate creates a URL-safe slug from a title.
// Deprecated: resource URLs must use Resolve to enforce the UUID/custom-slug policy.
func Generate(title string) string {
	title = strings.TrimSpace(title)
	title = strings.ToLower(title)

	cjkCount := 0
	for _, r := range title {
		if unicode.Is(unicode.Han, r) {
			cjkCount++
		}
	}

	if cjkCount > 0 {
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		return fmt.Sprintf("article-%d%04d", time.Now().Unix(), r.Intn(10000))
	}

	s := nonAlphaNum.ReplaceAllString(title, "-")
	s = strings.Trim(s, "-")
	s = regexp.MustCompile(`-+`).ReplaceAllString(s, "-")

	if s == "" {
		return fmt.Sprintf("article-%d", time.Now().Unix())
	}
	return s
}
