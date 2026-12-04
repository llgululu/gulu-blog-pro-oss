package service

import (
	"errors"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/slug"
)

// resolveSlug applies one URL policy to articles, categories and tags.
func resolveSlug(value string) (string, error) {
	resolved, err := slug.Resolve(value)
	if errors.Is(err, slug.ErrInvalid) {
		return "", response.ErrBadRequest(slug.ErrInvalid.Error())
	}
	if err != nil {
		return "", response.ErrInternal("生成 Slug 失败，请重试")
	}
	return resolved, nil
}
