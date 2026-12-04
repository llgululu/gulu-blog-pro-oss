package repository

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type ArticleRepository struct {
	coll         *mongo.Collection
	categoryColl *mongo.Collection
	tagColl      *mongo.Collection
}

func NewArticleRepository(db *mongo.Database) *ArticleRepository {
	return &ArticleRepository{
		coll:         db.Collection(model.ArticleCollection),
		categoryColl: db.Collection(model.CategoryCollection),
		tagColl:      db.Collection(model.TagCollection),
	}
}

// articleListSort preserves creation order for legacy documents without a pin
// timestamp, while newly pinned articles take precedence. _id stabilizes paging.
func articleListSort() bson.D {
	return bson.D{{Key: "is_top", Value: -1}, {Key: "pinned_at", Value: -1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}
}

// publishedFilter returns the standard filter for public-facing article queries.
// Excludes drafts, soft-deleted, and hidden articles.
func publishedFilter() bson.M {
	return bson.M{"status": "published", "deleted_at": nil, "hidden": bson.M{"$ne": true}}
}

func (r *ArticleRepository) FindPublished(ctx context.Context, page, pageSize int64, categoryID, tag, keyword, sort string) ([]model.ArticleListResponse, int64, error) {
	filter := publishedFilter()
	if categoryID != "" {
		if oid, err := primitive.ObjectIDFromHex(categoryID); err == nil {
			filter["category_id"] = oid
		}
	}
	if tag != "" {
		// Tag might be an ObjectID hex (from frontend) — resolve to tag name.
		tagName := tag
		if oid, err := primitive.ObjectIDFromHex(tag); err == nil {
			var t model.Tag
			if err := r.tagColl.FindOne(ctx, bson.M{"_id": oid}).Decode(&t); err == nil {
				tagName = t.Name
			}
		}
		filter["tags"] = tagName
	}
	if keyword != "" {
		regex := primitive.Regex{Pattern: regexp.QuoteMeta(keyword), Options: "i"}
		filter["$or"] = bson.A{
			bson.M{"title": regex},
			bson.M{"tags": regex},
			bson.M{
				"is_encrypted": bson.M{"$ne": true},
				"password": bson.M{"$in": bson.A{nil, ""}},
				"$or": bson.A{bson.M{"summary": regex}, bson.M{"content_md": regex}},
			},
		}
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSkip((page - 1) * pageSize).SetLimit(pageSize)
	switch sort {
	case "popular":
		opts.SetSort(bson.D{{Key: "views", Value: -1}, {Key: "created_at", Value: -1}})
	default: // "newest", "oldest", or empty
		opts.SetSort(articleListSort())
	}

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	articles := make([]model.Article, 0)
	if err := cursor.All(ctx, &articles); err != nil {
		return nil, 0, err
	}

	list := r.buildListResponse(ctx, articles)
	for i := range list {
		if list[i].IsEncrypted {
			// Older summaries may have been derived from protected content.
			list[i].Summary = ""
		}
	}
	return list, total, nil
}

func (r *ArticleRepository) FindBySlug(ctx context.Context, slug string) (*model.Article, error) {
	var a model.Article
	err := r.coll.FindOne(ctx, bson.M{"slug": slug, "status": "published", "deleted_at": nil, "hidden": bson.M{"$ne": true}}).Decode(&a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// FindPublishedByID looks up a published, non-deleted, non-hidden article by its
// ObjectID. Unlike FindByID (admin-only), it applies the public-facing filter.
func (r *ArticleRepository) FindPublishedByID(ctx context.Context, id primitive.ObjectID) (*model.Article, error) {
	filter := publishedFilter()
	filter["_id"] = id
	var a model.Article
	if err := r.coll.FindOne(ctx, filter).Decode(&a); err != nil {
		return nil, err
	}
	return &a, nil
}

// FindPublishedByIdentifier resolves a public article by its slug, falling back
// to an ObjectID lookup when the identifier is a valid hex id and no slug
// matches. This lets URLs like /article/<slug> and /article/<id> both work.
func (r *ArticleRepository) FindPublishedByIdentifier(ctx context.Context, identifier string) (*model.Article, error) {
	a, err := r.FindBySlug(ctx, identifier)
	if err == nil {
		return a, nil
	}
	if oid, e := primitive.ObjectIDFromHex(identifier); e == nil {
		return r.FindPublishedByID(ctx, oid)
	}
	return nil, err
}

func (r *ArticleRepository) IncViews(ctx context.Context, id primitive.ObjectID) {
	r.coll.UpdateByID(ctx, id, bson.M{"$inc": bson.M{"views": 1}})
}

func (r *ArticleRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Article, error) {
	var a model.Article
	err := r.coll.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *ArticleRepository) FindAll(ctx context.Context, page, pageSize int64, status, keyword, categoryID, tagID string) ([]model.ArticleListResponse, int64, error) {
	filter := bson.M{"deleted_at": nil}
	if status != "" && status != "all" {
		filter["status"] = status
	}
	if categoryID != "" {
		oid, err := primitive.ObjectIDFromHex(categoryID)
		if err != nil {
			return nil, 0, err
		}
		filter["category_id"] = oid
	}
	if tagID != "" {
		oid, err := primitive.ObjectIDFromHex(tagID)
		if err != nil {
			return nil, 0, err
		}
		var tag model.Tag
		if err := r.tagColl.FindOne(ctx, bson.M{"_id": oid}).Decode(&tag); err != nil {
			if err == mongo.ErrNoDocuments {
				return []model.ArticleListResponse{}, 0, nil
			}
			return nil, 0, err
		}
		// Match canonical tag names as well as IDs saved by older editors.
		filter["tags"] = bson.M{"$in": []string{tag.Name, oid.Hex()}}
	}
	if keyword != "" {
		filter["$or"] = bson.A{
			bson.M{"title": primitive.Regex{Pattern: regexp.QuoteMeta(keyword), Options: "i"}},
			bson.M{"slug": primitive.Regex{Pattern: regexp.QuoteMeta(keyword), Options: "i"}},
		}
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSkip((page - 1) * pageSize).SetLimit(pageSize).
		// 置顶文章在管理列表同样置顶，与前台排序一致
		SetSort(articleListSort())

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	articles := make([]model.Article, 0)
	if err := cursor.All(ctx, &articles); err != nil {
		return nil, 0, err
	}

	return r.buildListResponse(ctx, articles), total, nil
}

func (r *ArticleRepository) Create(ctx context.Context, article *model.Article) error {
	if article.ID.IsZero() { article.ID = primitive.NewObjectID() }
	now := time.Now()
	article.CreatedAt = now
	article.UpdatedAt = now
	article.PinnedAt = nil
	if article.IsTop {
		article.PinnedAt = &now
	}
	_, err := r.coll.InsertOne(ctx, article)
	return err
}

func (r *ArticleRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	_, err := r.coll.UpdateByID(ctx, id, pinnedContentUpdate(update, false))
	return err
}

func (r *ArticleRepository) SoftDelete(ctx context.Context, id primitive.ObjectID) error {
	now := time.Now()
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}})
	return err
}

func (r *ArticleRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string, isTop *bool, moveToTop bool) error {
	set := bson.M{"status": status}
	if isTop != nil {
		set["is_top"] = *isTop
	}
	_, err := r.coll.UpdateByID(ctx, id, pinnedContentUpdate(set, moveToTop))
	return err
}

func (r *ArticleRepository) IncLikes(ctx context.Context, id primitive.ObjectID, delta int) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$inc": bson.M{"likes": delta}})
	return err
}

// IsLikedBy reports whether the given fingerprint has already liked the article.
func (r *ArticleRepository) IsLikedBy(ctx context.Context, id primitive.ObjectID, fingerprint string) (bool, error) {
	count, err := r.coll.CountDocuments(ctx, bson.M{"_id": id, "liked_fingerprints": fingerprint})
	return count > 0, err
}

// AddLike records a like from the fingerprint and increments the like counter.
// $addToSet keeps the operation idempotent for the same fingerprint.
func (r *ArticleRepository) AddLike(ctx context.Context, id primitive.ObjectID, fingerprint string) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{
		"$addToSet": bson.M{"liked_fingerprints": fingerprint},
		"$inc":      bson.M{"likes": 1},
	})
	return err
}

// RemoveLike cancels a like from the fingerprint and decrements the counter.
func (r *ArticleRepository) RemoveLike(ctx context.Context, id primitive.ObjectID, fingerprint string) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{
		"$pull": bson.M{"liked_fingerprints": fingerprint},
		"$inc":  bson.M{"likes": -1},
	})
	return err
}

func (r *ArticleRepository) IncCommentCount(ctx context.Context, id primitive.ObjectID, delta int) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$inc": bson.M{"comment_count": delta}})
	return err
}

func (r *ArticleRepository) SlugExists(ctx context.Context, slug string, excludeID primitive.ObjectID) (bool, error) {
	filter := bson.M{"slug": slug, "deleted_at": nil}
	if !excludeID.IsZero() {
		filter["_id"] = bson.M{"$ne": excludeID}
	}
	count, err := r.coll.CountDocuments(ctx, filter)
	return count > 0, err
}

func (r *ArticleRepository) CountByCategory(ctx context.Context, categoryID primitive.ObjectID) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{
		"category_id": categoryID,
		"status":      "published",
		"deleted_at":  nil,
		"hidden":      bson.M{"$ne": true},
	})
}

func (r *ArticleRepository) CountByTag(ctx context.Context, tagName string) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{
		"tags":       tagName,
		"status":     "published",
		"deleted_at": nil,
		"hidden":     bson.M{"$ne": true},
	})
}

// buildListResponse converts raw Article documents into API-facing
// ArticleListResponse values, enriching tags and category with id+name.
func (r *ArticleRepository) buildListResponse(ctx context.Context, articles []model.Article) []model.ArticleListResponse {
	// Collect all unique category IDs and tag names.
	catIDs := make(map[primitive.ObjectID]struct{})
	tagNames := make(map[string]struct{})
	for _, a := range articles {
		if !a.CategoryID.IsZero() {
			catIDs[a.CategoryID] = struct{}{}
		}
		for _, t := range a.Tags {
			tagNames[t] = struct{}{}
		}
	}

	// Bulk-load categories.
	categories := make(map[primitive.ObjectID]model.Category)
	if len(catIDs) > 0 {
		ids := make([]primitive.ObjectID, 0, len(catIDs))
		for id := range catIDs {
			ids = append(ids, id)
		}
		cursor, _ := r.categoryColl.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
		if cursor != nil {
			defer cursor.Close(ctx)
			var cats []model.Category
			if cursor.All(ctx, &cats) == nil {
				for _, c := range cats {
					categories[c.ID] = c
				}
			}
		}
	}

	// Bulk-load tags.
	var tags []model.Tag
	if len(tagNames) > 0 {
		names := make([]string, 0, len(tagNames))
		for n := range tagNames {
			names = append(names, n)
		}
		cursor, _ := r.tagColl.Find(ctx, articleTagFilter(names))
		if cursor != nil {
			defer cursor.Close(ctx)
			if cursor.All(ctx, &tags) != nil {
				tags = nil
			}
		}
	}

	// Build responses.
	list := make([]model.ArticleListResponse, 0, len(articles))
	for _, a := range articles {
		item := model.ArticleListResponse{
			ID:           a.ID,
			Title:        a.Title,
			Slug:         a.Slug,
			Summary:      a.Summary,
			Cover:        a.Cover,
			Views:        a.Views,
			Likes:        a.Likes,
			CommentCount: a.CommentCount,
			Status:       a.Status,
			IsTop:        a.IsTop,
			IsEncrypted:  a.PasswordProtected(),
			Hidden:       a.Hidden,
			CreatedAt:    a.CreatedAt,
			UpdatedAt:    a.UpdatedAt,
		}

		// Attach category ref.
		if !a.CategoryID.IsZero() {
			if c, ok := categories[a.CategoryID]; ok {
				item.Category = &model.RefItem{ID: c.ID.Hex(), Name: c.Name}
			}
		}

		// Attach tag refs.
		item.Tags = articleTagRefs(a.Tags, tags)

		list = append(list, item)
	}
	return list
}

// BuildDetailResponse converts an Article to an ArticleDetailResponse with
// enriched category and tag references.
func (r *ArticleRepository) BuildDetailResponse(ctx context.Context, a *model.Article) *model.ArticleDetailResponse {
	resp := &model.ArticleDetailResponse{
		ID:           a.ID,
		Title:        a.Title,
		Slug:         a.Slug,
		Summary:      a.Summary,
		Content:      a.ContentMD,
		Cover:        a.Cover,
		Views:        a.Views,
		Likes:        a.Likes,
		CommentCount: a.CommentCount,
		Status:       a.Status,
		IsTop:        a.IsTop,
		IsEncrypted:  a.PasswordProtected(),
		CreatedAt:    a.CreatedAt,
		UpdatedAt:    a.UpdatedAt,
	}

	// Attach category ref.
	if !a.CategoryID.IsZero() {
		var cat model.Category
		if err := r.categoryColl.FindOne(ctx, bson.M{"_id": a.CategoryID}).Decode(&cat); err == nil {
			resp.Category = &model.RefItem{ID: cat.ID.Hex(), Name: cat.Name}
		}
	}

	// Attach tag refs.
	resp.Tags = make([]model.RefItem, 0, len(a.Tags))
	if len(a.Tags) > 0 {
		cursor, _ := r.tagColl.Find(ctx, articleTagFilter(a.Tags))
		if cursor != nil {
			defer cursor.Close(ctx)
			var ts []model.Tag
			if cursor.All(ctx, &ts) == nil {
				resp.Tags = articleTagRefs(a.Tags, ts)
			}
		}
	}

	return resp
}
