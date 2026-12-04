package service

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/iputil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type LogService struct {
	loginLogRepo *repository.LoginLogRepository
}

func NewLogService(loginLogRepo *repository.LoginLogRepository) *LogService {
	return &LogService{loginLogRepo: loginLogRepo}
}

func (s *LogService) ListLoginLogs(ctx context.Context, page, pageSize int64) ([]model.LoginLog, int64, error) {
	logs, total, err := s.loginLogRepo.FindPaged(ctx, page, pageSize)
	if err != nil {
		return nil, 0, response.ErrInternal("获取登录日志失败")
	}
	return logs, total, nil
}

func (s *LogService) RecordLogin(ctx context.Context, username, ip, userAgent string, success bool, reason string) error {
	entry := &model.LoginLog{
		Username:  username,
		IP:        ip,
		Location:  iputil.Lookup(ip),
		UserAgent: userAgent,
		Success:   success,
		Reason:    reason,
		CreatedAt: time.Now(),
	}
	err := s.loginLogRepo.Insert(ctx, entry)
	if err != nil {
		log.Error().Err(err).Msg("Failed to record login")
	}
	return err
}

func (s *LogService) ClearLoginLogs(ctx context.Context) error {
	if err := s.loginLogRepo.DeleteAll(ctx); err != nil {
		return response.ErrInternal("清空登录日志失败")
	}
	return nil
}
