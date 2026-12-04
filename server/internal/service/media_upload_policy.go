package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
)

const uploadMultipartAllowance int64 = 1024 * 1024

// MediaUploadPolicy is the authenticated, non-secret subset needed by upload clients.
type MediaUploadPolicy struct {
	ImageMaxSize int64    `json:"image_max_size"`
	VideoMaxSize int64    `json:"video_max_size"`
	ImageFormats []string `json:"image_formats"`
}

func defaultMediaUploadPolicy() MediaUploadPolicy {
	return MediaUploadPolicy{ImageMaxSize: 5 * 1024 * 1024, VideoMaxSize: 100 * 1024 * 1024, ImageFormats: []string{"jpg", "jpeg", "png", "gif", "webp"}}
}

func parseUploadSize(raw, label string) (int64, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	// Leave room for multipart overhead and LimitReader's extra byte.
	if err != nil || value <= 0 || value > (1<<63-1)-uploadMultipartAllowance {
		return 0, response.ErrBadRequest(label + "必须是有效的正整数字节数")
	}
	return value, nil
}

func parseImageUploadFormats(raw string) ([]string, error) {
	var formats []string
	if strings.HasPrefix(strings.TrimSpace(raw), "[") {
		if err := json.Unmarshal([]byte(raw), &formats); err != nil {
			return nil, response.ErrBadRequest("图片格式配置无效")
		}
	} else {
		formats = strings.Split(raw, ",")
	}
	allowed := map[string]bool{"jpg": true, "jpeg": true, "png": true, "gif": true, "webp": true}
	seen := make(map[string]bool)
	result := make([]string, 0, len(formats))
	for _, value := range formats {
		format := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), ".")
		if !allowed[format] {
			return nil, response.ErrBadRequest("图片格式仅支持 JPG、JPEG、PNG、GIF、WebP，至少选择一种")
		}
		if !seen[format] {
			result = append(result, format)
			seen[format] = true
		}
	}
	if len(result) == 0 {
		return nil, response.ErrBadRequest("至少允许一种图片格式")
	}
	return result, nil
}

func mediaUploadPolicy(config map[string]string) (MediaUploadPolicy, error) {
	policy := defaultMediaUploadPolicy()
	var err error
	if raw := config["upload_max_size"]; raw != "" {
		policy.ImageMaxSize, err = parseUploadSize(raw, "图片大小上限")
		if err != nil {
			return policy, err
		}
	}
	if raw := config["upload_video_max_size"]; raw != "" {
		policy.VideoMaxSize, err = parseUploadSize(raw, "视频大小上限")
		if err != nil {
			return policy, err
		}
	}
	if raw := config["upload_allowed_types"]; raw != "" {
		policy.ImageFormats, err = parseImageUploadFormats(raw)
		if err != nil {
			return policy, err
		}
	}
	return policy, nil
}

func validateUploadConfig(config map[string]string) error {
	for _, field := range []struct{ key, label string }{{"upload_max_size", "图片大小上限"}, {"upload_video_max_size", "视频大小上限"}} {
		if raw, exists := config[field.key]; exists {
			if _, err := parseUploadSize(raw, field.label); err != nil {
				return err
			}
		}
	}
	if raw, exists := config["upload_allowed_types"]; exists {
		if _, err := parseImageUploadFormats(raw); err != nil {
			return err
		}
	}
	return nil
}

func (s *MediaService) UploadPolicy(ctx context.Context) (MediaUploadPolicy, error) {
	config, err := s.configService.GetAll(ctx)
	if err != nil {
		return MediaUploadPolicy{}, err
	}
	return mediaUploadPolicy(config)
}

func (p MediaUploadPolicy) RequestLimit() int64 {
	limit := p.ImageMaxSize
	if p.VideoMaxSize > limit {
		limit = p.VideoMaxSize
	}
	return limit + uploadMultipartAllowance
}

func uploadSizeMessage(label string, limit int64) string {
	return fmt.Sprintf("%s大小不能超过%sMB", label, strconv.FormatFloat(float64(limit)/(1024*1024), 'f', -1, 64))
}
