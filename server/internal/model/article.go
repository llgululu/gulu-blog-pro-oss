package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const ArticleCollection = "articles"

type Article struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title        string             `bson:"title" json:"title"`
	Slug         string             `bson:"slug" json:"slug"`
	Summary      string             `bson:"summary" json:"summary"`
	ContentMD    string             `bson:"content_md" json:"content_md"`
	ContentHTML  string             `bson:"content_html" json:"content_html"`
	Cover        string             `bson:"cover" json:"cover"`
	CategoryID   primitive.ObjectID `bson:"category_id" json:"category_id"`
	CategoryName string             `bson:"-" json:"category_name,omitempty"`
	Tags         []string           `bson:"tags" json:"tags"`
	Views        int64              `bson:"views" json:"view_count"`
	Likes        int64              `bson:"likes" json:"like_count"`
	CommentCount int64              `bson:"comment_count" json:"comment_count"`
	Status       string             `bson:"status" json:"status"` // "published" | "draft" | "scheduled"
	IsTop        bool               `bson:"is_top" json:"is_top"`
	PinnedAt     *time.Time         `bson:"pinned_at,omitempty" json:"-"`
	// PublishAt is the scheduled publish time. When set in the future the article
	// is kept in "scheduled" status until the publisher flips it to "published".
	PublishAt   *time.Time `bson:"publish_at,omitempty" json:"publish_at,omitempty"`
	Password    string     `bson:"password,omitempty" json:"-"`
	IsEncrypted bool       `bson:"is_encrypted" json:"is_encrypted"`
	Hidden      bool       `bson:"hidden" json:"hidden"`
	// LikedFingerprints stores the fingerprints that have liked this article so
	// the like action can be toggled on/off. Hidden from JSON responses.
	LikedFingerprints []string   `bson:"liked_fingerprints,omitempty" json:"-"`
	CreatedAt         time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt         *time.Time `bson:"deleted_at" json:"deleted_at,omitempty"`
}

// PasswordProtected fails closed for legacy records whose flag and hash disagree.
func (a *Article) PasswordProtected() bool {
	return a.IsEncrypted || a.Password != ""
}

// RefItem is a minimal {id, name} pair embedded in list responses.
type RefItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ArticleListResponse is used for list responses with category name joined.
type ArticleListResponse struct {
	ID           primitive.ObjectID `json:"id"`
	Title        string             `json:"title"`
	Slug         string             `json:"slug"`
	Summary      string             `json:"summary"`
	Cover        string             `json:"cover"`
	Category     *RefItem           `json:"category,omitempty"`
	Tags         []RefItem          `json:"tags"`
	Views        int64              `json:"view_count"`
	Likes        int64              `json:"like_count"`
	CommentCount int64              `json:"comment_count"`
	Status       string             `json:"status"`
	IsTop        bool               `json:"is_top"`
	IsEncrypted  bool               `json:"is_encrypted"`
	Hidden       bool               `json:"hidden"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// CreateArticleRequest is the DTO for creating articles.
type CreateArticleRequest struct {
	Title      string   `json:"title" binding:"required"`
	Slug       string   `json:"slug"`
	Summary    *string  `json:"summary"`
	Content    string   `json:"content" binding:"required"`
	Cover      string   `json:"cover"`
	CategoryID string   `json:"category_id"`
	Tags       []string `json:"tags"`
	Status     string   `json:"status"`
	IsTop      *bool    `json:"is_top"`
	// PublishAt is an optional RFC3339 timestamp. When it is in the future the
	// article is scheduled and auto-published at that time.
	PublishAt string `json:"publish_at"`
	Password  string `json:"password"`
}

// UpdateArticleRequest distinguishes omitted metadata from explicit clearing.
// Slug is ignored on update because article URLs are immutable.
type UpdateArticleRequest struct {
	Title      *string  `json:"title"`
	Slug       string   `json:"slug"`
	Summary    *string  `json:"summary"`
	Content    *string  `json:"content"`
	Cover      *string  `json:"cover"`
	CategoryID *string  `json:"category_id"`
	Tags       []string `json:"tags"`
	Status     *string  `json:"status"`
	IsTop      *bool    `json:"is_top"`
	PublishAt  *string  `json:"publish_at"`
	Password   *string  `json:"password"`
}

// ArticleDetailResponse is the public-facing article detail with enriched
// category and tag references, content HTML, and like state.
type ArticleDetailResponse struct {
	ID           primitive.ObjectID `json:"id"`
	Title        string             `json:"title"`
	Slug         string             `json:"slug"`
	Summary      string             `json:"summary"`
	Content      string             `json:"content"`
	Cover        string             `json:"cover"`
	Category     *RefItem           `json:"category,omitempty"`
	Tags         []RefItem          `json:"tags"`
	Views        int64              `json:"view_count"`
	Likes        int64              `json:"like_count"`
	CommentCount int64              `json:"comment_count"`
	Status       string             `json:"status"`
	IsTop        bool               `json:"is_top"`
	IsLiked      bool               `json:"is_liked"`
	IsEncrypted  bool               `json:"is_encrypted"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}
