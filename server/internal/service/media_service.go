package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"log/slog"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type MediaService struct {
	mediaRepo     *repository.MediaRepository
	configService *SiteConfigService
}

func NewMediaService(mediaRepo *repository.MediaRepository, configService *SiteConfigService) *MediaService {
	return &MediaService{mediaRepo: mediaRepo, configService: configService}
}

func (s *MediaService) ListPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Media, int64, error) {
	list, total, err := s.mediaRepo.FindPaged(ctx, page, pageSize, keyword)
	if err != nil {
		return nil, 0, response.ErrInternal("获取媒体列表失败")
	}
	return list, total, nil
}

func (s *MediaService) getProvider(ctx context.Context) (StorageProvider, error) {
	configs, err := s.configService.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	storageType := configs["image_storage_type"]
	if storageType == "s3" {
		s3cfg := S3Config{
			Endpoint:     configs["s3_endpoint"],
			Region:       configs["s3_region"],
			Bucket:       configs["s3_bucket"],
			AccessKey:    configs["s3_access_key"],
			SecretKey:    configs["s3_secret_key"],
			UsePathStyle: configs["s3_use_path_style"] == "true",
		}
		return NewS3Storage(s3cfg)
	}

	// Default: local storage
	uploadDir := configs["upload_dir"]
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	return NewLocalStorage(uploadDir), nil
}

func (s *MediaService) getCompressConfig(ctx context.Context) *CompressConfig {
	configs, err := s.configService.GetAll(ctx)
	if err != nil || configs["image_compress_enabled"] != "true" {
		return nil
	}
	quality := 80
	if v := configs["image_compress_quality"]; v != "" {
		if q, e := parseInt(v); e == nil && q > 0 && q <= 100 {
			quality = q
		}
	}
	maxW := 1920
	if v := configs["image_compress_max_width"]; v != "" {
		if w, e := parseInt(v); e == nil && w > 0 {
			maxW = w
		}
	}
	maxH := 1080
	if v := configs["image_compress_max_height"]; v != "" {
		if h, e := parseInt(v); e == nil && h > 0 {
			maxH = h
		}
	}
	return &CompressConfig{
		Enabled:   true,
		Quality:   quality,
		MaxWidth:  maxW,
		MaxHeight: maxH,
		Format:    configs["image_compress_format"],
	}
}

func (s *MediaService) getWatermarkConfig(ctx context.Context) *WatermarkConfig {
	configs, err := s.configService.GetAll(ctx)
	if err != nil || configs["image_watermark_enabled"] != "true" {
		return nil
	}
	opacity := 0.3
	if v := configs["image_watermark_opacity"]; v != "" {
		if o, e := parseFloat(v); e == nil && o > 0 && o <= 1.0 {
			opacity = o
		}
	}
	fontSize := 24
	if v := configs["image_watermark_font_size"]; v != "" {
		if f, e := parseInt(v); e == nil && f > 0 {
			fontSize = f
		}
	}
	return &WatermarkConfig{
		Enabled:  true,
		Text:     configs["image_watermark_text"],
		Position: configs["image_watermark_position"],
		Opacity:  opacity,
		FontSize: fontSize,
	}
}

func parseInt(s string) (int, error) {
	var v int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			v = v*10 + int(c-'0')
		} else {
			return 0, fmt.Errorf("invalid")
		}
	}
	return v, nil
}

func parseFloat(s string) (float64, error) {
	var result, decimal float64
	var divisor float64 = 10
	var hasDot bool
	for _, c := range s {
		if c >= '0' && c <= '9' {
			d := float64(c - '0')
			if hasDot {
				decimal += d / divisor
				divisor *= 10
			} else {
				result = result*10 + d
			}
		} else if c == '.' {
			hasDot = true
		} else {
			return 0, fmt.Errorf("invalid")
		}
	}
	return result + decimal, nil
}

func (s *MediaService) Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader) (*model.Media, error) {
	ext := strings.ToLower(getExt(header.Filename))
	policy, err := s.UploadPolicy(ctx)
	if err != nil {
		return nil, err
	}
	data, isVideo, err := readMediaData(file, header, ext, policy)
	if err != nil {
		return nil, err
	}

	// Image processing (compression + watermark)
	var compress *CompressConfig
	var watermark *WatermarkConfig
	if !isVideo {
		compress = s.getCompressConfig(ctx)
		watermark = s.getWatermarkConfig(ctx)
	}
	var width, height int
	if compress != nil || watermark != nil {
		var processedExt string
		data, processedExt, width, height = ProcessImage(data, ext, compress, watermark)
		if processedExt != "" {
			ext = processedExt
		}
	}

	// Get dimensions if not extracted by processing
	if !isVideo && (width == 0 || height == 0) {
		if cfg, _, derr := image.DecodeConfig(bytes.NewReader(data)); derr == nil {
			width, height = cfg.Width, cfg.Height
		}
	}

	filename := uuid.New().String() + ext

	// Get storage provider
	provider, err := s.getProvider(ctx)
	if err != nil {
		return nil, response.ErrBadRequest("存储配置错误: " + err.Error())
	}

	url, err := provider.Save(ctx, filename, data)
	if err != nil {
		return nil, response.ErrInternal("文件保存失败: " + err.Error())
	}

	media := &model.Media{
		URL:          url,
		FileName:     filename,
		OriginalName: header.Filename,
		Size:         int64(len(data)),
		Format:       strings.TrimPrefix(ext, "."),
		Width:        width,
		Height:       height,
		CreatedAt:    time.Now(),
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		provider.Delete(ctx, filename)
		return nil, response.ErrInternal("保存媒体记录失败")
	}

	return media, nil
}

func (s *MediaService) Delete(ctx context.Context, id primitive.ObjectID) error {
	media, err := s.mediaRepo.FindByID(ctx, id)
	if err != nil {
		return response.ErrNotFound("媒体不存在")
	}

	if err := s.mediaRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除媒体记录失败")
	}

	// Delete from storage provider
	provider, err := s.getProvider(ctx)
	if err != nil {
		slog.Warn("failed to get storage provider for delete", "error", err)
		return nil
	}
	if err := provider.Delete(ctx, media.FileName); err != nil {
		slog.Warn("failed to delete file from storage", "error", err, "filename", media.FileName)
	}

	return nil
}

// getExt extracts the file extension from a filename.
func getExt(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[i:]
		}
		if name[i] == '/' || name[i] == '\\' {
			break
		}
	}
	return ""
}

// Validate actual bytes before selecting storage; video bypasses image processing.
func readMediaData(file io.Reader, header *multipart.FileHeader, ext string, policy MediaUploadPolicy) ([]byte, bool, error) {
	videoType := map[string]string{".mp4": "video/mp4", ".webm": "video/webm"}[ext]
	isVideo := videoType != ""
	if !isVideo {
		allowed := false
		for _, format := range policy.ImageFormats {
			if ext == "."+format {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, false, response.ErrBadRequest("不支持的图片格式，请检查上传设置")
		}
	}
	limit := policy.ImageMaxSize
	label := "图片"
	if isVideo {
		limit = policy.VideoMaxSize
		label = "视频"
	}
	message := uploadSizeMessage(label, limit)
	if header.Size > limit {
		return nil, isVideo, response.ErrBadRequest(message)
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, isVideo, response.ErrInternal("读取文件失败")
	}
	if int64(len(data)) > limit {
		return nil, isVideo, response.ErrBadRequest(message)
	}
	if len(data) == 0 {
		return nil, isVideo, response.ErrBadRequest("文件不能为空")
	}
	if isVideo && http.DetectContentType(data) != videoType {
		return nil, true, response.ErrBadRequest("视频文件内容与格式不匹配，请上传有效的 MP4 或 WebM 视频")
	}
	return data, isVideo, nil
}
