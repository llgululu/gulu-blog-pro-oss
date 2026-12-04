package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/jwt"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type authUserRepository interface {
	FindByUsername(context.Context, string) (*model.User, error)
	FindByID(context.Context, primitive.ObjectID) (*model.User, error)
	UpdateUsername(context.Context, primitive.ObjectID, string) error
	UpdateRefreshToken(context.Context, primitive.ObjectID, string) error
	ClearRefreshToken(context.Context, primitive.ObjectID) error
}

type AuthService struct {
	userRepo authUserRepository
	rdb      *redis.Client
	cfg      *config.Config
}

func NewAuthService(userRepo *repository.UserRepository, rdb *redis.Client, cfg *config.Config) *AuthService {
	return &AuthService{userRepo: userRepo, rdb: rdb, cfg: cfg}
}

// CurrentUser reads the account rather than trusting a cached browser profile.
func (s *AuthService) CurrentUser(ctx context.Context, userID primitive.ObjectID) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, response.ErrUnauthorized("用户不存在，请重新登录")
	}
	if err != nil {
		return nil, response.ErrInternal("读取账号失败，请稍后重试")
	}
	return user, nil
}

var loginUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)

// ChangeUsername preserves the user ID, password and ID-based login sessions.
func (s *AuthService) ChangeUsername(ctx context.Context, userID primitive.ObjectID, username, currentPassword string) (*model.User, error) {
	username = strings.TrimSpace(username)
	if !loginUsernamePattern.MatchString(username) {
		return nil, response.ErrBadRequest("用户名需为 3–32 位字母、数字、下划线、点或短横线")
	}
	user, err := s.CurrentUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
		// A failed password check is a form error; it must not trigger session refresh.
		return nil, response.ErrBadRequest("当前密码错误")
	}
	if err := s.userRepo.UpdateUsername(ctx, userID, username); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, response.ErrConflict("该用户名已被使用")
		}
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, response.ErrUnauthorized("用户不存在，请重新登录")
		}
		return nil, response.ErrInternal("保存用户名失败，请稍后重试")
	}
	user.Username = username
	return user, nil
}

// Login validates credentials and returns access + refresh tokens.
func (s *AuthService) Login(ctx context.Context, username, password string) (*model.User, string, string, error) {
	user, err := s.userRepo.FindByUsername(ctx, username)
	if err != nil {
		return nil, "", "", response.ErrUnauthorized("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", "", response.ErrUnauthorized("用户名或密码错误")
	}

	userID := user.ID.Hex()
	accessToken, err := jwt.GenerateAccessToken(userID, s.cfg.JWTSecret, s.cfg.JWTAccessExpiry)
	if err != nil {
		return nil, "", "", response.ErrInternal("生成令牌失败")
	}

	refreshToken, err := jwt.GenerateRefreshToken(userID, s.cfg.JWTRefreshSecret, s.cfg.JWTRefreshExpiry)
	if err != nil {
		return nil, "", "", response.ErrInternal("生成令牌失败")
	}

	// Store refresh token hash in DB
	hashedRefresh := hashToken(refreshToken)
	if err := s.userRepo.UpdateRefreshToken(ctx, user.ID, hashedRefresh); err != nil {
		return nil, "", "", response.ErrInternal("更新令牌失败")
	}

	return user, accessToken, refreshToken, nil
}

// Logout revokes both current tokens and clears the persisted refresh token.
func (s *AuthService) Logout(ctx context.Context, userID primitive.ObjectID, accessToken, refreshToken string) error {
	if accessToken != "" {
		if err := s.rdb.Set(ctx, "blacklist:"+hashToken(accessToken), "1", s.cfg.JWTAccessExpiry).Err(); err != nil {
			return fmt.Errorf("failed to revoke access token: %w", err)
		}
	}
	// Blacklist refresh token in Redis (TTL = refresh token expiry)
	if refreshToken != "" {
		hashed := hashToken(refreshToken)
		err := s.rdb.Set(ctx, "blacklist:"+hashed, "1", s.cfg.JWTRefreshExpiry).Err()
		if err != nil {
			return fmt.Errorf("failed to blacklist token: %w", err)
		}
	}

	return s.userRepo.ClearRefreshToken(ctx, userID)
}

// RefreshToken validates the refresh token and returns a new access token.
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	// Check blacklist
	hashed := hashToken(refreshToken)
	exists, err := s.rdb.Exists(ctx, "blacklist:"+hashed).Result()
	if err != nil {
		return "", response.ErrInternal("令牌验证失败")
	}
	if exists > 0 {
		return "", response.ErrUnauthorized("令牌已失效")
	}

	// Parse refresh token
	claims, err := jwt.ParseToken(refreshToken, s.cfg.JWTRefreshSecret, "refresh")
	if err != nil {
		return "", response.ErrUnauthorized("无效的刷新令牌")
	}

	// Verify refresh token matches DB
	objectID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		return "", response.ErrUnauthorized("无效的用户ID")
	}

	user, err := s.userRepo.FindByID(ctx, objectID)
	if err != nil {
		return "", response.ErrUnauthorized("用户不存在")
	}

	if user.RefreshToken != hashed {
		return "", response.ErrUnauthorized("令牌不匹配")
	}

	// Generate new access token
	newAccessToken, err := jwt.GenerateAccessToken(claims.UserID, s.cfg.JWTSecret, s.cfg.JWTAccessExpiry)
	if err != nil {
		return "", response.ErrInternal("生成令牌失败")
	}

	return newAccessToken, nil
}

func hashToken(token string) string {
	h := sha256.New()
	h.Write([]byte(token))
	return hex.EncodeToString(h.Sum(nil))
}
