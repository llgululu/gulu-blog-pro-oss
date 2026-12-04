package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

// imageConfigDefaults holds the default values for all image-related config keys.
var imageConfigDefaults = map[string]string{
	"image_storage_type":       "local",
	"s3_endpoint":              "",
	"s3_region":                "",
	"s3_bucket":                "",
	"s3_access_key":            "",
	"s3_secret_key":            "",
	"s3_use_path_style":        "false",
	"image_compress_enabled":   "false",
	"image_compress_quality":   "80",
	"image_compress_max_width":  "1920",
	"image_compress_max_height": "1080",
	"image_compress_format":    "original",
	"image_watermark_enabled":  "false",
	"image_watermark_text":     "",
	"image_watermark_position": "bottom-right",
	"image_watermark_opacity":  "0.3",
	"image_watermark_font_size": "24",
}

// knownImageConfigKeys is the set of keys that may be updated through the API.
var knownImageConfigKeys = map[string]bool{
	"image_storage_type":       true,
	"s3_endpoint":              true,
	"s3_region":                true,
	"s3_bucket":                true,
	"s3_access_key":            true,
	"s3_secret_key":            true,
	"s3_use_path_style":        true,
	"image_compress_enabled":   true,
	"image_compress_quality":   true,
	"image_compress_max_width":  true,
	"image_compress_max_height": true,
	"image_compress_format":    true,
	"image_watermark_enabled":  true,
	"image_watermark_text":     true,
	"image_watermark_position": true,
	"image_watermark_opacity":  true,
	"image_watermark_font_size": true,
}

// ImageConfigHandler manages image storage and processing configuration.
type ImageConfigHandler struct {
	configService *service.SiteConfigService
}

// NewImageConfigHandler creates a new ImageConfigHandler.
func NewImageConfigHandler(configService *service.SiteConfigService) *ImageConfigHandler {
	return &ImageConfigHandler{configService: configService}
}

// GetConfig handles GET /api/admin/image-config
// Returns all image config keys with defaults applied for any missing values.
func (h *ImageConfigHandler) GetConfig(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	configs, err := h.configService.GetAll(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	result := make(map[string]string)
	for key, defaultVal := range imageConfigDefaults {
		if val, ok := configs[key]; ok {
			result[key] = val
		} else {
			result[key] = defaultVal
		}
	}

	response.Success(c, result)
}

// UpdateConfig handles PUT /api/admin/image-config
// Updates only known image config keys; unknown keys are silently ignored.
func (h *ImageConfigHandler) UpdateConfig(c *gin.Context) {
	var input map[string]string
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	updates := make(map[string]string)
	for key, value := range input {
		if knownImageConfigKeys[key] {
			updates[key] = value
		}
	}

	if len(updates) == 0 {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "没有有效的配置项")
		return
	}

	if err := h.configService.Update(c.Request.Context(), updates); err != nil {
		response.HandleAppError(c, err)
		return
	}

	response.SuccessWithMessage(c, "媒体存储与图片处理配置更新成功", nil)
}

// testConnectionRequest is the JSON body for the test-connection endpoint.
type testConnectionRequest struct {
	S3Endpoint     string `json:"s3_endpoint"`
	S3Region       string `json:"s3_region"`
	S3Bucket       string `json:"s3_bucket"`
	S3AccessKey    string `json:"s3_access_key"`
	S3SecretKey    string `json:"s3_secret_key"`
	S3UsePathStyle string `json:"s3_use_path_style"`
}

// TestConnection handles POST /api/admin/image-config/test
// Tests S3 connectivity by uploading and then deleting a small test file.
func (h *ImageConfigHandler) TestConnection(c *gin.Context) {
	var req testConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	if req.S3Endpoint == "" || req.S3Bucket == "" || req.S3AccessKey == "" || req.S3SecretKey == "" {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "缺少必要的S3配置参数")
		return
	}

	usePathStyle := false
	if req.S3UsePathStyle != "" {
		var err error
		usePathStyle, err = strconv.ParseBool(req.S3UsePathStyle)
		if err != nil {
			usePathStyle = false
		}
	}

	storage, err := service.NewS3Storage(service.S3Config{
		Endpoint:     req.S3Endpoint,
		Region:       req.S3Region,
		Bucket:       req.S3Bucket,
		AccessKey:    req.S3AccessKey,
		SecretKey:    req.S3SecretKey,
		UsePathStyle: usePathStyle,
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "S3配置错误: "+err.Error())
		return
	}

	ctx := c.Request.Context()
	testFilename := "test-connection.txt"
	testContent := []byte("test")

	if _, err := storage.Save(ctx, testFilename, testContent); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "S3上传测试失败: "+err.Error())
		return
	}

	if err := storage.Delete(ctx, testFilename); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "S3删除测试失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "S3连接测试成功", nil)
}
