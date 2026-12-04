package service

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type DonationService struct {
	donationRepo *repository.DonationRepository
}

func NewDonationService(donationRepo *repository.DonationRepository) *DonationService {
	return &DonationService{donationRepo: donationRepo}
}

func (s *DonationService) Upsert(ctx context.Context, input model.DonationInput) (*model.Donation, error) {
	if input.Amount < 0 {
		return nil, response.ErrBadRequest("捐赠金额不能为负数")
	}
	donation := model.Donation{
		Name:      input.Name,
		Amount:    input.Amount,
		Message:   input.Message,
		DonatedAt: input.DonatedAt,
		CreatedAt: time.Now(),
	}
	if err := s.donationRepo.UpsertByName(ctx, &donation); err != nil {
		return nil, response.ErrInternal("保存捐赠记录失败")
	}
	return &donation, nil
}

func (s *DonationService) List(ctx context.Context) ([]model.Donation, error) {
	list, err := s.donationRepo.List(ctx)
	if err != nil {
		return nil, response.ErrInternal("获取捐赠记录失败")
	}
	return list, nil
}

func (s *DonationService) Delete(ctx context.Context, id primitive.ObjectID) error {
	if err := s.donationRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除捐赠记录失败")
	}
	return nil
}
