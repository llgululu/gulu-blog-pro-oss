package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type externalLink struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
}

var externalIconKey = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var externalBrandIconKey = regexp.MustCompile(`^si:[a-zA-Z0-9_-]+$`)

func validExternalURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil || strings.TrimSpace(value) != value || strings.ContainsAny(value, "\r\n\t ") {
		return false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
		return parsed.Hostname() != "" && strings.HasPrefix(strings.ToLower(value), strings.ToLower(parsed.Scheme)+"://")
	case "mailto":
		return strings.Contains(parsed.Opaque, "@") && !strings.HasPrefix(parsed.Opaque, "@") && !strings.HasSuffix(parsed.Opaque, "@")
	}
	return false
}

func validateExternalLinks(raw string) error {
	var links []externalLink
	if err := json.Unmarshal([]byte(raw), &links); err != nil || links == nil {
		return fmt.Errorf("外链配置必须是列表")
	}
	seen := make(map[string]bool)
	for _, link := range links {
		if strings.TrimSpace(link.ID) == "" || strings.TrimSpace(link.Title) == "" || seen[link.ID] {
			return fmt.Errorf("外链标题不能为空，且 ID 必须唯一")
		}
		seen[link.ID] = true
		if !validExternalURL(link.URL) {
			return fmt.Errorf("「%s」的链接须为有效的 http、https 或 mailto 地址", link.Title)
		}
		if link.Icon != "" && !externalIconKey.MatchString(link.Icon) && !externalBrandIconKey.MatchString(link.Icon) &&
			!(strings.HasPrefix(link.Icon, "/") && !strings.HasPrefix(link.Icon, "//")) &&
			!(validExternalURL(link.Icon) && !strings.HasPrefix(strings.ToLower(link.Icon), "mailto:")) {
			return fmt.Errorf("「%s」的图标须为内置图标或图片地址", link.Title)
		}
	}
	return nil
}
