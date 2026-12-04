package service

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/markdown"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

// resolveArticleSummary keeps manual excerpts and never derives public text from
// password-protected content.
func resolveArticleSummary(summary *string, contentHTML string, encrypted bool) string {
	if summary != nil && strings.TrimSpace(*summary) != "" {
		return *summary
	}
	if encrypted {
		return ""
	}
	return markdown.SummaryFromHTML(contentHTML, 200)
}

// parsePublishAt parses an optional RFC3339 publish time. It returns nil when
// the input is empty or unparseable.
func parsePublishAt(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil
	}
	return &t
}

// resolveStatus forces the "scheduled" status when a future publish time is set.
func resolveStatus(status string, publishAt *time.Time) string {
	if publishAt != nil && publishAt.After(time.Now()) {
		return "scheduled"
	}
	return status
}

type ArticleService struct {
	articleRepo  *repository.ArticleRepository
	categoryRepo *repository.CategoryRepository
	tagRepo      *repository.TagRepository
}

func NewArticleService(articleRepo *repository.ArticleRepository, categoryRepo *repository.CategoryRepository, tagRepo *repository.TagRepository) *ArticleService {
	return &ArticleService{articleRepo: articleRepo, categoryRepo: categoryRepo, tagRepo: tagRepo}
}

func (s *ArticleService) ListPublished(ctx context.Context, page, pageSize int64, categoryID, tag, keyword, sort string) ([]model.ArticleListResponse, int64, error) {
	list, total, err := s.articleRepo.FindPublished(ctx, page, pageSize, categoryID, tag, keyword, sort)
	if err != nil {
		return nil, 0, response.ErrInternal("获取文章列表失败")
	}
	return list, total, nil
}

func (s *ArticleService) GetBySlug(ctx context.Context, slug string) (*model.ArticleDetailResponse, error) {
	article, err := s.articleRepo.FindPublishedByIdentifier(ctx, slug)
	if err != nil {
		return nil, response.ErrNotFound("文章不存在")
	}
	go s.articleRepo.IncViews(context.Background(), article.ID)
	resp := s.articleRepo.BuildDetailResponse(ctx, article)
	if article.PasswordProtected() {
		resp.Content = ""
		resp.Summary = ""
		resp.IsEncrypted = true
	}
	return resp, nil
}

func (s *ArticleService) GetByID(ctx context.Context, id primitive.ObjectID) (*model.Article, error) {
	article, err := s.articleRepo.FindByID(ctx, id)
	if err != nil {
		return nil, response.ErrNotFound("文章不存在")
	}
	return article, nil
}

func (s *ArticleService) GetAdminDetail(ctx context.Context, id primitive.ObjectID) *model.ArticleDetailResponse {
	article, err := s.articleRepo.FindByID(ctx, id)
	if err != nil {
		return nil
	}
	return s.articleRepo.BuildDetailResponse(ctx, article)
}

func (s *ArticleService) ListAll(ctx context.Context, page, pageSize int64, status, keyword, categoryID, tagID string) ([]model.ArticleListResponse, int64, error) {
	list, total, err := s.articleRepo.FindAll(ctx, page, pageSize, status, keyword, categoryID, tagID)
	if err != nil {
		return nil, 0, response.ErrInternal("获取文章列表失败")
	}
	return list, total, nil
}

func (s *ArticleService) Create(ctx context.Context, req *model.CreateArticleRequest) (*model.Article, error) {
	resolved, err := resolveSlug(req.Slug)
	if err != nil {
		return nil, err
	}
	req.Slug = resolved
	exists, err := s.articleRepo.SlugExists(ctx, req.Slug, primitive.NilObjectID)
	if err != nil {
		return nil, response.ErrInternal("检查slug失败")
	}
	if exists {
		return nil, response.NewAppError(409, response.ErrCodeSlugDuplicate, "Slug 已存在")
	}

	contentHTML, err := markdown.ToHTML(req.Content)
	if err != nil {
		return nil, response.ErrInternal("Markdown转换失败")
	}

	var categoryID primitive.ObjectID
	if req.CategoryID != "" {
		categoryID, _ = primitive.ObjectIDFromHex(req.CategoryID)
	}
	if req.Status == "" {
		req.Status = "draft"
	}
	publishAt := parsePublishAt(req.PublishAt)

	article := &model.Article{
		Title: req.Title, Slug: req.Slug, Summary: resolveArticleSummary(req.Summary, contentHTML, req.Password != ""),
		ContentMD: req.Content, ContentHTML: contentHTML,
		Cover: req.Cover, CategoryID: categoryID, Tags: req.Tags,
		Status: resolveStatus(req.Status, publishAt), IsTop: req.IsTop != nil && *req.IsTop,
		PublishAt: publishAt,
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, response.ErrInternal("密码加密失败")
		}
		article.IsEncrypted = true
		article.Password = string(hash)
	}

	if err := s.articleRepo.Create(ctx, article); err != nil {
		return nil, response.ErrInternal("创建文章失败")
	}
	go s.syncCategoryTagCounts(context.Background())
	return article, nil
}

func (s *ArticleService) Update(ctx context.Context, id primitive.ObjectID, req *model.UpdateArticleRequest) (*model.Article, error) {
	// Slug remains immutable, including legacy slugs outside the new whitelist.
	article, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	update := bson.M{}
	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			return nil, response.ErrBadRequest("文章标题不能为空")
		}
		update["title"] = *req.Title
	}
	contentHTML := article.ContentHTML
	if req.Content != nil {
		if strings.TrimSpace(*req.Content) == "" {
			return nil, response.ErrBadRequest("文章正文不能为空")
		}
		contentHTML, err = markdown.ToHTML(*req.Content)
		if err != nil {
			return nil, response.ErrInternal("Markdown转换失败")
		}
		update["content_md"] = *req.Content
		update["content_html"] = contentHTML
	}
	if req.Cover != nil {
		update["cover"] = *req.Cover
	}
	if req.CategoryID != nil {
		var categoryID primitive.ObjectID
		if *req.CategoryID != "" {
			categoryID, err = primitive.ObjectIDFromHex(*req.CategoryID)
			if err != nil {
				return nil, response.ErrBadRequest("分类 ID 无效")
			}
		}
		update["category_id"] = categoryID
	}
	publishAt := article.PublishAt
	if req.PublishAt != nil {
		publishAt = parsePublishAt(*req.PublishAt)
		update["publish_at"] = publishAt
	}
	if req.Status != nil {
		update["status"] = resolveStatus(*req.Status, publishAt)
	} else if req.PublishAt != nil {
		update["status"] = resolveStatus(article.Status, publishAt)
	}
	if req.Tags != nil {
		update["tags"] = req.Tags
	}
	if req.IsTop != nil {
		update["is_top"] = *req.IsTop
	}
	encrypted := article.PasswordProtected()
	if req.Password != nil {
		encrypted = *req.Password != ""
		if encrypted {
			hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
			if err != nil {
				return nil, response.ErrInternal("密码加密失败")
			}
			update["password"] = string(hash)
		} else {
			update["password"] = ""
		}
		update["is_encrypted"] = encrypted
	}
	if req.Summary != nil {
		update["summary"] = resolveArticleSummary(req.Summary, contentHTML, encrypted)
	}

	if err := s.articleRepo.Update(ctx, id, update); err != nil {
		return nil, response.ErrInternal("更新文章失败")
	}
	go s.syncCategoryTagCounts(context.Background())
	return s.articleRepo.FindByID(ctx, id)
}

func (s *ArticleService) Delete(ctx context.Context, id primitive.ObjectID) error {
	if err := s.articleRepo.SoftDelete(ctx, id); err != nil {
		return response.ErrInternal("删除文章失败")
	}
	go s.syncCategoryTagCounts(context.Background())
	return nil
}

func (s *ArticleService) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string, isTop *bool, moveToTop bool) error {
	if moveToTop && (isTop == nil || !*isTop) {
		return response.ErrBadRequest("移到最前时必须设置 is_top 为 true")
	}
	if err := s.articleRepo.UpdateStatus(ctx, id, status, isTop, moveToTop); err != nil {
		return response.ErrInternal("更新状态失败")
	}
	go s.syncCategoryTagCounts(context.Background())
	return nil
}

func (s *ArticleService) ToggleHidden(ctx context.Context, id primitive.ObjectID, hidden bool) error {
	if err := s.articleRepo.Update(ctx, id, bson.M{"hidden": hidden}); err != nil {
		return response.ErrInternal("更新隐藏状态失败")
	}
	return nil
}

// Like toggles the like state for an article. When a fingerprint is supplied,
// a second call from the same fingerprint cancels the like. Without a
// fingerprint it falls back to a plain increment. It returns the resulting
// liked state and the updated like count.
func (s *ArticleService) Like(ctx context.Context, slug string, fingerprint string) (bool, int64, error) {
	article, err := s.articleRepo.FindPublishedByIdentifier(ctx, slug)
	if err != nil {
		return false, 0, response.ErrNotFound("文章不存在")
	}

	// No fingerprint: cannot track per-user state, just increment.
	if fingerprint == "" {
		if err := s.articleRepo.IncLikes(ctx, article.ID, 1); err != nil {
			return false, 0, response.ErrInternal("点赞失败")
		}
		return true, article.Likes + 1, nil
	}

	liked, err := s.articleRepo.IsLikedBy(ctx, article.ID, fingerprint)
	if err != nil {
		return false, 0, response.ErrInternal("点赞失败")
	}
	if liked {
		if err := s.articleRepo.RemoveLike(ctx, article.ID, fingerprint); err != nil {
			return false, 0, response.ErrInternal("取消点赞失败")
		}
		return false, article.Likes - 1, nil
	}
	if err := s.articleRepo.AddLike(ctx, article.ID, fingerprint); err != nil {
		return false, 0, response.ErrInternal("点赞失败")
	}
	return true, article.Likes + 1, nil
}

// VerifyPassword checks the password for an encrypted article and returns the
// full detail response on success.
func (s *ArticleService) VerifyPassword(ctx context.Context, slug, password string) (*model.ArticleDetailResponse, error) {
	article, err := s.articleRepo.FindPublishedByIdentifier(ctx, slug)
	if err != nil {
		return nil, response.ErrNotFound("文章不存在")
	}
	if !article.PasswordProtected() {
		return nil, response.ErrBadRequest("该文章未加密")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(article.Password), []byte(password)); err != nil {
		return nil, response.ErrBadRequest("密码错误")
	}
	return s.articleRepo.BuildDetailResponse(ctx, article), nil
}

// syncCategoryTagCounts recalculates article_count for all categories and tags.
func (s *ArticleService) syncCategoryTagCounts(ctx context.Context) {
	// Recount for categories
	categories, err := s.categoryRepo.FindAll(ctx)
	if err == nil {
		for _, cat := range categories {
			count, _ := s.articleRepo.CountByCategory(ctx, cat.ID)
			s.categoryRepo.UpdateArticleCount(ctx, cat.ID, count)
		}
	}

	// Recount for tags
	tags, err := s.tagRepo.FindAll(ctx)
	if err == nil {
		for _, tag := range tags {
			count, _ := s.articleRepo.CountByTag(ctx, tag.Name)
			s.tagRepo.UpdateArticleCount(ctx, tag.ID, count)
		}
	}
}
