package service

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/slug"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ColumnStore interface {
	Create(context.Context, *model.Column) error
	FindByID(context.Context, primitive.ObjectID) (*model.Column, error)
	FindBySlug(context.Context, string) (*model.Column, error)
	List(context.Context, model.ColumnQuery) ([]model.Column, int64, error)
	FindByArticle(context.Context, primitive.ObjectID, bool) ([]model.Column, error)
	UpdateMetadata(context.Context, primitive.ObjectID, model.ColumnMetadataPatch) (*model.Column, error)
	UpdateWithDirectory(context.Context, primitive.ObjectID, int64, model.ColumnMetadataPatch, []primitive.ObjectID) (*model.Column, error)
	Delete(context.Context, primitive.ObjectID) error
	ReplaceArticles(context.Context, primitive.ObjectID, int64, []primitive.ObjectID) (*model.Column, error)
	SetMembership(context.Context, primitive.ObjectID, primitive.ObjectID, bool) (*model.Column, error)
}
type ColumnArticleReader interface {
	FindByID(context.Context, primitive.ObjectID) (*model.Article, error)
	FindPublishedByIdentifier(context.Context, string) (*model.Article, error)
	LoadColumnArticles(context.Context, []primitive.ObjectID, bool) ([]model.ColumnArticleRecord, error)
}
type ColumnService struct {
	store    ColumnStore
	articles ColumnArticleReader
}

func NewColumnService(store ColumnStore, articles ColumnArticleReader) *ColumnService {
	return &ColumnService{store: store, articles: articles}
}

func columnError(err error) error {
	if err == nil {
		return nil
	}
	var app *response.AppError
	if errors.As(err, &app) {
		return err
	}
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return response.ErrNotFound("专栏或文章不存在")
	case errors.Is(err, repository.ErrColumnRevisionConflict):
		return response.ErrConflict("目录已被修改，请重新加载后再保存")
	case errors.Is(err, repository.ErrColumnTooLarge):
		return response.ErrBadRequest("专栏目录过大，请拆分为多个专栏")
	case mongo.IsDuplicateKeyError(err):
		return response.ErrConflict("专栏 Slug 已存在")
	default:
		return response.ErrInternal("专栏操作失败，请重试")
	}
}
func validateColumnQuery(q *model.ColumnQuery) error {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 10
	}
	if q.Page > math.MaxInt64/q.PageSize {
		return response.ErrBadRequest("页码过大")
	}
	if q.Kind != "" && q.Kind != "tutorial" && q.Kind != "collection" {
		return response.ErrBadRequest("无效的专栏类型")
	}
	if q.Status != "" && q.Status != "draft" && q.Status != "published" {
		return response.ErrBadRequest("无效的专栏状态")
	}
	if utf8.RuneCountInString(q.Keyword) > 120 {
		return response.ErrBadRequest("搜索关键词过长")
	}
	return nil
}
func validateColumnPatch(p *model.ColumnMetadataPatch) error {
	if p.MoveToTop {
		if p.IsTop != nil && !*p.IsTop {
			return response.ErrBadRequest("移到最前不能同时取消置顶")
		}
		isTop := true
		p.IsTop = &isTop
	}
	if p.DescriptionFormat != nil && *p.DescriptionFormat != "text" && *p.DescriptionFormat != "markdown" {
		return response.ErrBadRequest("无效的专栏介绍格式")
	}
	if p.Name != nil {
		v := strings.TrimSpace(*p.Name)
		p.Name = &v
		if v == "" || utf8.RuneCountInString(v) > 120 {
			return response.ErrBadRequest("专栏名称需为 1 至 120 个字符")
		}
	}
	if p.Summary != nil {
		v := strings.TrimSpace(*p.Summary)
		if utf8.RuneCountInString(v) > 200 {
			return response.ErrBadRequest("专栏摘要不能超过 200 个字符")
		}
		p.Summary = &v
	}
	if p.Description != nil && utf8.RuneCountInString(*p.Description) > 4000 {
		return response.ErrBadRequest("专栏介绍不能超过 4000 个字符")
	}
	if p.Cover != nil && len(*p.Cover) > 2048 {
		return response.ErrBadRequest("封面地址过长")
	}
	if p.Kind != nil && *p.Kind != "tutorial" && *p.Kind != "collection" {
		return response.ErrBadRequest("无效的专栏类型")
	}
	if p.Status != nil && *p.Status != "draft" && *p.Status != "published" {
		return response.ErrBadRequest("无效的专栏状态")
	}
	if p.Progress != nil && *p.Progress != "ongoing" && *p.Progress != "completed" {
		return response.ErrBadRequest("无效的连载状态")
	}
	return nil
}
func publicColumn(c *model.Column, count int64) model.ColumnPublic {
	format := c.DescriptionFormat
	if format == "" {
		format = "text"
	}
	return model.ColumnPublic{ID: c.ID, Name: c.Name, Slug: c.Slug, Cover: c.Cover, Summary: c.Summary, Description: c.Description, DescriptionFormat: format, Kind: c.Kind, Progress: c.Progress, IsTop: c.IsTop, SortOrder: c.SortOrder, ArticleCount: count, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
}
func (s *ColumnService) publicCounts(ctx context.Context, cols []model.Column) (map[primitive.ObjectID]int64, error) {
	ids := []primitive.ObjectID{}
	seen := map[primitive.ObjectID]bool{}
	for _, c := range cols {
		for _, id := range c.ArticleIDs {
			if !seen[id] {
				ids = append(ids, id)
				seen[id] = true
			}
		}
	}
	items, err := s.articles.LoadColumnArticles(ctx, ids, true)
	if err != nil {
		return nil, columnError(err)
	}
	visible := map[primitive.ObjectID]bool{}
	for _, a := range items {
		visible[a.ID] = true
	}
	counts := map[primitive.ObjectID]int64{}
	for _, c := range cols {
		for _, id := range c.ArticleIDs {
			if visible[id] {
				counts[c.ID]++
			}
		}
	}
	return counts, nil
}
func (s *ColumnService) ListPublic(ctx context.Context, q model.ColumnQuery) ([]model.ColumnPublic, int64, error) {
	q.Status = "published"
	if err := validateColumnQuery(&q); err != nil {
		return nil, 0, err
	}
	cols, total, err := s.store.List(ctx, q)
	if err != nil {
		return nil, 0, columnError(err)
	}
	counts, err := s.publicCounts(ctx, cols)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.ColumnPublic, 0, len(cols))
	for _, c := range cols {
		out = append(out, publicColumn(&c, counts[c.ID]))
	}
	return out, total, nil
}
func (s *ColumnService) ListAdmin(ctx context.Context, q model.ColumnQuery) ([]model.ColumnAdmin, int64, error) {
	if err := validateColumnQuery(&q); err != nil {
		return nil, 0, err
	}
	cols, total, err := s.store.List(ctx, q)
	if err != nil {
		return nil, 0, columnError(err)
	}
	out, err := s.adminSummaries(ctx, cols)
	return out, total, err
}
func (s *ColumnService) adminSummaries(ctx context.Context, cols []model.Column) ([]model.ColumnAdmin, error) {
	counts, err := s.publicCounts(ctx, cols)
	if err != nil {
		return nil, err
	}
	out := make([]model.ColumnAdmin, 0, len(cols))
	for _, c := range cols {
		out = append(out, model.ColumnAdmin{ColumnPublic: publicColumn(&c, counts[c.ID]), Status: c.Status, Revision: c.Revision, TotalArticleCount: int64(len(c.ArticleIDs))})
	}
	return out, nil
}
func (s *ColumnService) findPublic(ctx context.Context, slug string) (*model.Column, error) {
	c, err := s.store.FindBySlug(ctx, slug)
	if err != nil {
		return nil, columnError(err)
	}
	if c.Status != "published" {
		return nil, response.ErrNotFound("专栏不存在")
	}
	return c, nil
}
func (s *ColumnService) GetPublic(ctx context.Context, slug string) (*model.ColumnPublic, error) {
	c, err := s.findPublic(ctx, slug)
	if err != nil {
		return nil, err
	}
	counts, err := s.publicCounts(ctx, []model.Column{*c})
	if err != nil {
		return nil, err
	}
	out := publicColumn(c, counts[c.ID])
	return &out, nil
}
func (s *ColumnService) GetAdmin(ctx context.Context, id primitive.ObjectID) (*model.ColumnAdmin, error) {
	c, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, columnError(err)
	}
	items, err := s.adminSummaries(ctx, []model.Column{*c})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}
func (s *ColumnService) Create(ctx context.Context, r *model.CreateColumnRequest) (*model.ColumnAdmin, error) {
	if r.DescriptionFormat == "" {
		r.DescriptionFormat = "markdown"
	}
	if r.Kind == "" {
		r.Kind = "tutorial"
	}
	if r.Status == "" {
		r.Status = "draft"
	}
	if r.Progress == "" {
		r.Progress = "ongoing"
	}
	p := model.ColumnMetadataPatch{Name: &r.Name, Cover: &r.Cover, Summary: &r.Summary, Description: &r.Description, DescriptionFormat: &r.DescriptionFormat, Kind: &r.Kind, Status: &r.Status, Progress: &r.Progress, IsTop: &r.IsTop}
	if err := validateColumnPatch(&p); err != nil {
		return nil, err
	}
	if len(r.Slug) > 128 {
		return nil, response.ErrBadRequest("Slug 不能超过 128 个字符")
	}
	resolved, err := slug.Resolve(r.Slug)
	if err != nil {
		return nil, response.ErrBadRequest(err.Error())
	}
	ids, err := s.validateDirectoryIDs(ctx, r.ArticleIDs, nil)
	if err != nil {
		return nil, err
	}
	c := &model.Column{Name: *p.Name, Slug: resolved, Cover: r.Cover, Summary: *p.Summary, Description: r.Description, DescriptionFormat: r.DescriptionFormat, Kind: r.Kind, Status: r.Status, Progress: r.Progress, IsTop: r.IsTop, SortOrder: r.SortOrder, ArticleIDs: ids}
	counts, err := s.publicCounts(ctx, []model.Column{*c})
	if err != nil {
		return nil, err
	}
	count := counts[c.ID]
	if err := s.store.Create(ctx, c); err != nil {
		return nil, columnError(err)
	}
	return &model.ColumnAdmin{ColumnPublic: publicColumn(c, count), Status: c.Status, Revision: c.Revision, TotalArticleCount: int64(len(c.ArticleIDs))}, nil
}
func (s *ColumnService) Update(ctx context.Context, id primitive.ObjectID, r *model.UpdateColumnRequest) (*model.ColumnAdmin, error) {
	if r.Slug != nil {
		return nil, response.ErrBadRequest("专栏 Slug 创建后不可修改")
	}
	if err := validateColumnPatch(&r.ColumnMetadataPatch); err != nil {
		return nil, err
	}
	if r.ArticleIDs == nil {
		if r.Revision != nil {
			return nil, response.ErrBadRequest("请同时提交完整目录和有效版本")
		}
		if _, err := s.store.UpdateMetadata(ctx, id, r.ColumnMetadataPatch); err != nil {
			return nil, columnError(err)
		}
		return s.GetAdmin(ctx, id)
	}
	if r.Revision == nil || *r.Revision < 1 {
		return nil, response.ErrBadRequest("请提交有效的目录版本")
	}
	current, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, columnError(err)
	}
	if current.Revision != *r.Revision {
		return nil, columnError(repository.ErrColumnRevisionConflict)
	}
	ids, err := s.validateDirectoryIDs(ctx, *r.ArticleIDs, current.ArticleIDs)
	if err != nil {
		return nil, err
	}
	// Resolve response data before committing; a post-write read failure must not
	// turn a confirmed save into an error that encourages an unsafe retry.
	candidate := *current
	candidate.ArticleIDs = ids
	counts, err := s.publicCounts(ctx, []model.Column{candidate})
	if err != nil {
		return nil, err
	}
	saved, err := s.store.UpdateWithDirectory(ctx, id, *r.Revision, r.ColumnMetadataPatch, ids)
	if err != nil {
		return nil, columnError(err)
	}
	return &model.ColumnAdmin{ColumnPublic: publicColumn(saved, counts[id]), Status: saved.Status, Revision: saved.Revision, TotalArticleCount: int64(len(saved.ArticleIDs))}, nil
}
func (s *ColumnService) Delete(ctx context.Context, id primitive.ObjectID) error {
	return columnError(s.store.Delete(ctx, id))
}

func (s *ColumnService) directoryEntries(ctx context.Context, c *model.Column, publicOnly bool) ([]model.ColumnArticleEntry, error) {
	items, err := s.articles.LoadColumnArticles(ctx, c.ArticleIDs, publicOnly)
	if err != nil {
		return nil, columnError(err)
	}
	byID := map[primitive.ObjectID]model.ColumnArticleRecord{}
	for _, a := range items {
		byID[a.ID] = a
	}
	result := make([]model.ColumnArticleEntry, 0, len(items))
	for _, id := range c.ArticleIDs {
		a, exists := byID[id]
		if publicOnly && !exists {
			continue
		}
		entry := model.ColumnArticleEntry{ID: id, Title: a.Title, Slug: a.Slug, Cover: a.Cover, IsEncrypted: a.IsEncrypted, Position: int64(len(result) + 1)}
		if !publicOnly {
			entry.Status = a.Status
			entry.Hidden = a.Hidden
			entry.Missing = !exists || a.DeletedAt != nil
			if entry.Missing && entry.Title == "" {
				entry.Title = "文章已删除或不存在"
			}
		}
		result = append(result, entry)
	}
	return result, nil
}
func columnPage(items []model.ColumnArticleEntry, page, size int64) (*model.ColumnDirectory, error) {
	q := model.ColumnQuery{Page: page, PageSize: size}
	if err := validateColumnQuery(&q); err != nil {
		return nil, err
	}
	start := (q.Page - 1) * q.PageSize
	total := int64(len(items))
	if start > total {
		start = total
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}
	list := make([]model.ColumnArticleEntry, 0, end-start)
	list = append(list, items[start:end]...)
	return &model.ColumnDirectory{List: list, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}
func (s *ColumnService) GetPublicDirectory(ctx context.Context, slug string, page, size int64) (*model.ColumnDirectory, error) {
	c, err := s.findPublic(ctx, slug)
	if err != nil {
		return nil, err
	}
	items, err := s.directoryEntries(ctx, c, true)
	if err != nil {
		return nil, err
	}
	return columnPage(items, page, size)
}
func (s *ColumnService) GetAdminDirectory(ctx context.Context, id primitive.ObjectID, page, size int64) (*model.ColumnAdminDirectory, error) {
	c, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, columnError(err)
	}
	return s.adminDirectorySnapshot(ctx, c, page, size)
}
func (s *ColumnService) adminDirectorySnapshot(ctx context.Context, c *model.Column, page, size int64) (*model.ColumnAdminDirectory, error) {
	items, err := s.directoryEntries(ctx, c, false)
	if err != nil {
		return nil, err
	}
	data, err := columnPage(items, page, size)
	if err != nil {
		return nil, err
	}
	ids := slices.Clone(c.ArticleIDs)
	if ids == nil {
		ids = []primitive.ObjectID{}
	}
	return &model.ColumnAdminDirectory{ColumnDirectory: *data, ArticleIDs: ids, Revision: c.Revision}, nil
}
func (s *ColumnService) GetNavigation(ctx context.Context, slug string, id primitive.ObjectID) (*model.ColumnNavigation, error) {
	c, err := s.findPublic(ctx, slug)
	if err != nil {
		return nil, err
	}
	items, err := s.directoryEntries(ctx, c, true)
	if err != nil {
		return nil, err
	}
	for i, a := range items {
		if a.ID == id {
			n := &model.ColumnNavigation{Column: publicColumn(c, int64(len(items))), Position: int64(i + 1), Total: int64(len(items)), DirectoryPage: int64(i/30 + 1)}
			if i > 0 {
				n.PrevArticle = &items[i-1]
			}
			if i+1 < len(items) {
				n.NextArticle = &items[i+1]
			}
			return n, nil
		}
	}
	return nil, response.ErrNotFound("文章不在该专栏的公开目录中")
}
func (s *ColumnService) GetPublicArticleColumns(ctx context.Context, identifier string) ([]model.ColumnPublic, error) {
	a, err := s.articles.FindPublishedByIdentifier(ctx, identifier)
	if err != nil {
		return nil, columnError(err)
	}
	cols, err := s.store.FindByArticle(ctx, a.ID, true)
	if err != nil {
		return nil, columnError(err)
	}
	counts, err := s.publicCounts(ctx, cols)
	if err != nil {
		return nil, err
	}
	result := make([]model.ColumnPublic, 0, len(cols))
	for _, c := range cols {
		result = append(result, publicColumn(&c, counts[c.ID]))
	}
	return result, nil
}
func (s *ColumnService) GetAdminArticleColumns(ctx context.Context, id primitive.ObjectID) ([]model.ColumnAdmin, error) {
	if _, err := s.articles.FindByID(ctx, id); err != nil {
		return nil, columnError(err)
	}
	cols, err := s.store.FindByArticle(ctx, id, false)
	if err != nil {
		return nil, columnError(err)
	}
	return s.adminSummaries(ctx, cols)
}
func (s *ColumnService) ReplaceDirectory(ctx context.Context, id primitive.ObjectID, r *model.ReplaceColumnArticlesRequest) (*model.ColumnAdminDirectory, error) {
	if r.ArticleIDs == nil || r.Revision < 1 {
		return nil, response.ErrBadRequest("请提交完整目录和有效版本")
	}
	c, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, columnError(err)
	}
	ids, err := s.validateDirectoryIDs(ctx, *r.ArticleIDs, c.ArticleIDs)
	if err != nil {
		return nil, err
	}
	saved, err := s.store.ReplaceArticles(ctx, id, r.Revision, ids)
	if err != nil {
		return nil, columnError(err)
	}
	return s.adminDirectorySnapshot(ctx, saved, 1, 30)
}
func (s *ColumnService) SetMembership(ctx context.Context, id, articleID primitive.ObjectID, include bool) (*model.ColumnAdmin, error) {
	if include {
		if _, err := s.articles.FindByID(ctx, articleID); err != nil {
			return nil, columnError(err)
		}
	}
	if _, err := s.store.SetMembership(ctx, id, articleID, include); err != nil {
		return nil, columnError(err)
	}
	return s.GetAdmin(ctx, id)
}

func (s *ColumnService) validateDirectoryIDs(ctx context.Context, values []string, existing []primitive.ObjectID) ([]primitive.ObjectID, error) {
	ids := make([]primitive.ObjectID, 0, len(values))
	seen := map[primitive.ObjectID]bool{}
	for _, value := range values {
		oid, err := primitive.ObjectIDFromHex(value)
		if err != nil || seen[oid] {
			return nil, response.ErrBadRequest("目录包含无效或重复的文章 ID")
		}
		ids = append(ids, oid)
		seen[oid] = true
	}
	items, err := s.articles.LoadColumnArticles(ctx, ids, false)
	if err != nil {
		return nil, columnError(err)
	}
	valid := map[primitive.ObjectID]bool{}
	for _, a := range items {
		if a.DeletedAt == nil {
			valid[a.ID] = true
		}
	}
	for _, articleID := range ids {
		if !valid[articleID] && !slices.Contains(existing, articleID) {
			return nil, response.ErrBadRequest("不能添加已删除或不存在的文章")
		}
	}

	return ids, nil
}

// GetEventSnapshot reads the stored metadata and directory for admin hooks.
func (s *ColumnService) GetEventSnapshot(ctx context.Context, id primitive.ObjectID) (map[string]interface{}, error) {
	column, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, columnError(err)
	}
	data := structToMap(column)
	data["article_ids"] = column.ArticleIDs
	return pipelineData(data), nil
}
