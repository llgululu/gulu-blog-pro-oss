package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type BackupHandler struct {
	backupService *service.BackupService
}

func NewBackupHandler(backupService *service.BackupService) *BackupHandler {
	return &BackupHandler{backupService: backupService}
}

type BackupOptions struct {
	IncludeUploads  bool `json:"include_uploads"`
	IncludeAnalytics bool `json:"include_analytics"`
}

func (h *BackupHandler) Create(c *gin.Context) {
	var opts BackupOptions
	if err := c.ShouldBindJSON(&opts); err != nil {
		// No body or invalid JSON — use sensible defaults
		opts = BackupOptions{IncludeUploads: true, IncludeAnalytics: true}
	}

	filename := fmt.Sprintf("gulu-blog-backup-%s.tar.gz", time.Now().Format("20060102_150405"))
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "application/gzip")

	if err := h.backupService.ExportToWriter(c.Request.Context(), c.Writer, opts.IncludeUploads, opts.IncludeAnalytics); err != nil {
		// Headers already sent, cannot change status code — just abort.
		_ = err
	}
}

func (h *BackupHandler) Restore(c *gin.Context) {
	mode := c.DefaultQuery("mode", "merge")
	if mode != "merge" && mode != "replace" {
		mode = "merge"
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "请上传备份文件"})
		return
	}
	defer file.Close()

	result, err := h.backupService.ImportFromReader(c.Request.Context(), file, mode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    result,
	})
}

func (h *BackupHandler) Status(c *gin.Context) {
	status := h.backupService.GetStatus(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    status,
	})
}
