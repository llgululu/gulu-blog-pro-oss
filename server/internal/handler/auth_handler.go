package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	logService  *service.LogService
	cfg         *config.Config
	eventBus    *service.EventBus
}

func NewAuthHandler(authService *service.AuthService, logService *service.LogService, cfg *config.Config, eventBus *service.EventBus) *AuthHandler {
	return &AuthHandler{authService: authService, logService: logService, cfg: cfg, eventBus: eventBus}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ChangeUsernameRequest struct {
	Username        string `json:"username" binding:"required"`
	CurrentPassword string `json:"current_password" binding:"required"`
}

func (h *AuthHandler) CurrentUser(c *gin.Context) {
	userID, err := primitive.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		response.Error(c, http.StatusUnauthorized, response.ErrCodeUnauthorized, "未登录")
		return
	}
	user, err := h.authService.CurrentUser(c.Request.Context(), userID)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, gin.H{"username": user.Username, "nickname": user.Username, "avatar": user.Avatar})
}

func (h *AuthHandler) ChangeUsername(c *gin.Context) {
	userID, err := primitive.ObjectIDFromHex(c.GetString("userID"))
	if err != nil {
		response.Error(c, http.StatusUnauthorized, response.ErrCodeUnauthorized, "未登录")
		return
	}
	var req ChangeUsernameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请填写新用户名和当前密码")
		return
	}
	user, err := h.authService.ChangeUsername(c.Request.Context(), userID, req.Username, req.CurrentPassword)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, gin.H{"username": user.Username, "nickname": user.Username, "avatar": user.Avatar})
}

// Login handles POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "login.before",
		Data: map[string]interface{}{"username": req.Username, "ip": c.ClientIP(), "user_agent": c.Request.UserAgent()},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "登录被流水线拦截")
		return
	}

	user, accessToken, refreshToken, err := h.authService.Login(c.Request.Context(), req.Username, req.Password)
	ip := c.ClientIP()
	ua := c.GetHeader("User-Agent")
	if err != nil {
		// Record failed login
		h.eventBus.Emit(c.Request.Context(), service.Event{Name: "login.failed", Data: map[string]interface{}{
			"username": req.Username, "ip": ip, "user_agent": ua, "success": false, "reason": "authentication_failed",
		}})
		_ = h.logService.RecordLogin(c.Request.Context(), req.Username, ip, ua, false, err.Error())
		response.HandleAppError(c, err)
		return
	}

	// Record successful login
	_ = h.logService.RecordLogin(c.Request.Context(), req.Username, ip, ua, true, "")

	// Set cookies
	h.setTokenCookie(c, "access_token", accessToken, int(h.cfg.JWTAccessExpiry.Seconds()))
	h.setTokenCookie(c, "refresh_token", refreshToken, int(h.cfg.JWTRefreshExpiry.Seconds()))

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "login.after",
		Data: map[string]interface{}{"username": user.Username, "avatar": user.Avatar, "ip": ip, "user_agent": ua, "success": true},
	})

	response.Success(c, gin.H{
		"username": user.Username,
		"nickname": user.Username, // Use username as nickname for now
		"avatar":   user.Avatar,
	})
}

// Logout handles POST /api/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, response.ErrCodeUnauthorized, "未登录")
		return
	}

	objectID, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的用户ID")
		return
	}

	accessToken, _ := c.Cookie("access_token")
	refreshToken, _ := c.Cookie("refresh_token")

	if err := h.authService.Logout(c.Request.Context(), objectID, accessToken, refreshToken); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// Clear cookies
	h.clearTokenCookie(c, "access_token")
	h.clearTokenCookie(c, "refresh_token")

	response.SuccessWithMessage(c, "退出成功", nil)
}

// Refresh handles POST /api/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		response.Error(c, http.StatusUnauthorized, response.ErrCodeUnauthorized, "缺少刷新令牌")
		return
	}

	newAccessToken, err := h.authService.RefreshToken(c.Request.Context(), refreshToken)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	h.setTokenCookie(c, "access_token", newAccessToken, int(h.cfg.JWTAccessExpiry.Seconds()))

	response.SuccessWithMessage(c, "Token 刷新成功", nil)
}

func (h *AuthHandler) setTokenCookie(c *gin.Context, name, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	secure := c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
	c.SetCookie(name, value, maxAge, "/api", "", secure, true)
}

func (h *AuthHandler) clearTokenCookie(c *gin.Context, name string) {
	h.setTokenCookie(c, name, "", -1)
}
