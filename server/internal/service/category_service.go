package service

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
	articleRepo  *repository.ArticleRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository, articleRepo *repository.ArticleRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo, articleRepo: articleRepo}
}

func (s *CategoryService) List(ctx context.Context) ([]model.Category, error) {
	list, err := s.categoryRepo.FindAll(ctx)
	if err != nil {
		return nil, response.ErrInternal("获取分类列表失败")
	}
	// Dynamically count published articles per category
	for i := range list {
		count, _ := s.articleRepo.CountByCategory(ctx, list[i].ID)
		list[i].ArticleCount = count
	}
	return list, nil
}

func (s *CategoryService) ListPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Category, int64, error) {
	list, total, err := s.categoryRepo.FindPaged(ctx, page, pageSize, keyword)
	if err != nil {
		return nil, 0, response.ErrInternal("获取分类列表失败")
	}
	// Dynamically count published articles per category
	for i := range list {
		count, _ := s.articleRepo.CountByCategory(ctx, list[i].ID)
		list[i].ArticleCount = count
	}
	return list, total, nil
}

func (s *CategoryService) Create(ctx context.Context, req *model.CreateCategoryRequest) (*model.Category, error) {
	value := ""
	if req.Slug != nil {
		value = *req.Slug
	}
	resolved, err := resolveSlug(value)
	if err != nil {
		return nil, err
	}
	exists, err := s.categoryRepo.SlugExists(ctx, resolved, primitive.NilObjectID)
	if err != nil {
		return nil, response.ErrInternal("检查 Slug 失败")
	}
	if exists {
		return nil, response.ErrConflict("Slug 已存在")
	}

	cat := &model.Category{
		Name: req.Name, Slug: resolved,
		Description: req.Description, SortOrder: req.SortOrder,
	}

	if err := s.categoryRepo.Create(ctx, cat); err != nil {
		return nil, response.ErrInternal("创建分类失败")
	}
	return cat, nil
}

func (s *CategoryService) Update(ctx context.Context, id primitive.ObjectID, req *model.CreateCategoryRequest) (*model.Category, error) {
	update := bson.M{
		"name":        req.Name,
		"description": req.Description, "sort_order": req.SortOrder,
	}
	// Omitted slugs preserve existing links. Explicit blanks request a new UUID.
	if req.Slug != nil {
		resolved, err := resolveSlug(*req.Slug)
		if err != nil {
			return nil, err
		}
		exists, err := s.categoryRepo.SlugExists(ctx, resolved, id)
		if err != nil {
			return nil, response.ErrInternal("检查 Slug 失败")
		}
		if exists {
			return nil, response.ErrConflict("Slug 已存在")
		}
		update["slug"] = resolved
	}
	if err := s.categoryRepo.Update(ctx, id, update); err != nil {
		return nil, response.ErrInternal("更新分类失败")
	}
	return s.categoryRepo.FindByID(ctx, id)
}

func (s *CategoryService) Delete(ctx context.Context, id primitive.ObjectID) error {
	// Check if any articles use this category
	count, _ := s.articleRepo.CountByCategory(ctx, id)
	if count > 0 {
		return response.ErrBadRequest("该分类下还有文章，无法删除")
	}
	if err := s.categoryRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除分类失败")
	}
	return nil
}
