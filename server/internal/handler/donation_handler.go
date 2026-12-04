package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type DonationHandler struct {
	donationService *service.DonationService
	configRepo      *repository.SiteConfigRepository
}

func NewDonationHandler(donationService *service.DonationService, configRepo *repository.SiteConfigRepository) *DonationHandler {
	return &DonationHandler{donationService: donationService, configRepo: configRepo}
}

// PublicList returns the donation honor roll; empty when the site
// hides donation info (donate_visible !== "true").
// GET /api/donations
func (h *DonationHandler) PublicList(c *gin.Context) {
	if cfg, err := h.configRepo.FindByKey(c.Request.Context(), "donate_visible"); err != nil || cfg == nil || cfg.Value != "true" {
		response.Success(c, []model.Donation{})
		return
	}
	list, err := h.donationService.List(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, list)
}

// AdminList returns all donation records regardless of visibility.
// GET /api/admin/donations
func (h *DonationHandler) AdminList(c *gin.Context) {
	list, err := h.donationService.List(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, list)
}

// Upsert creates or overwrites a donation record by donor name.
// POST /api/admin/donations
func (h *DonationHandler) Upsert(c *gin.Context) {
	var input model.DonationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "参数错误")
		return
	}
	donation, err := h.donationService.Upsert(c.Request.Context(), input)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, donation)
}

// Delete removes a donation record.
// DELETE /api/admin/donations/:id
func (h *DonationHandler) Delete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "非法 ID")
		return
	}
	if err := h.donationService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, nil)
}
