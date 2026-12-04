package service

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type TagService struct {
	tagRepo     *repository.TagRepository
	articleRepo *repository.ArticleRepository
}

func NewTagService(tagRepo *repository.TagRepository, articleRepo *repository.ArticleRepository) *TagService {
	return &TagService{tagRepo: tagRepo, articleRepo: articleRepo}
}

func (s *TagService) List(ctx context.Context) ([]model.Tag, error) {
	list, err := s.tagRepo.FindAll(ctx)
	if err != nil {
		return nil, response.ErrInternal("获取标签列表失败")
	}
	// Dynamically count published articles per tag
	for i := range list {
		count, _ := s.articleRepo.CountByTag(ctx, list[i].Name)
		list[i].ArticleCount = count
	}
	return list, nil
}

func (s *TagService) ListPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Tag, int64, error) {
	list, total, err := s.tagRepo.FindPaged(ctx, page, pageSize, keyword)
	if err != nil {
		return nil, 0, response.ErrInternal("获取标签列表失败")
	}
	return list, total, nil
}

// ListPublicPaged reports the same public article counts as the legacy list.
func (s *TagService) ListPublicPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Tag, int64, error) {
	list, total, err := s.ListPaged(ctx, page, pageSize, keyword)
	if err != nil {
		return nil, 0, err
	}
	for i := range list {
		count, err := s.articleRepo.CountByTag(ctx, list[i].Name)
		if err != nil {
			return nil, 0, response.ErrInternal("获取标签文章数量失败")
		}
		list[i].ArticleCount = count
	}
	return list, total, nil
}

func (s *TagService) Create(ctx context.Context, req *model.CreateTagRequest) (*model.Tag, error) {
	value := ""
	if req.Slug != nil {
		value = *req.Slug
	}
	resolved, err := resolveSlug(value)
	if err != nil {
		return nil, err
	}
	exists, err := s.tagRepo.SlugExists(ctx, resolved, primitive.NilObjectID)
	if err != nil {
		return nil, response.ErrInternal("检查 Slug 失败")
	}
	if exists {
		return nil, response.ErrConflict("Slug 已存在")
	}

	tag := &model.Tag{Name: req.Name, Slug: resolved}
	if err := s.tagRepo.Create(ctx, tag); err != nil {
		return nil, response.ErrInternal("创建标签失败")
	}
	return tag, nil
}

func (s *TagService) Update(ctx context.Context, id primitive.ObjectID, req *model.CreateTagRequest) (*model.Tag, error) {
	update := bson.M{"name": req.Name}
	// Omitted slugs preserve existing links. Explicit blanks request a new UUID.
	if req.Slug != nil {
		resolved, err := resolveSlug(*req.Slug)
		if err != nil {
			return nil, err
		}
		exists, err := s.tagRepo.SlugExists(ctx, resolved, id)
		if err != nil {
			return nil, response.ErrInternal("检查 Slug 失败")
		}
		if exists {
			return nil, response.ErrConflict("Slug 已存在")
		}
		update["slug"] = resolved
	}
	if err := s.tagRepo.Update(ctx, id, update); err != nil {
		return nil, response.ErrInternal("更新标签失败")
	}
	return s.tagRepo.FindByID(ctx, id)
}

func (s *TagService) Delete(ctx context.Context, id primitive.ObjectID) error {
	if err := s.tagRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除标签失败")
	}
	return nil
}
