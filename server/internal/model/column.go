package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

const ColumnCollection = "columns"

type Column struct {
	ID                primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name              string               `bson:"name" json:"name"`
	Slug              string               `bson:"slug" json:"slug"`
	Cover             string               `bson:"cover" json:"cover"`
	Summary           string               `bson:"summary" json:"summary"`
	Description       string               `bson:"description" json:"description"`
	DescriptionFormat string               `bson:"description_format,omitempty" json:"description_format"`
	Kind              string               `bson:"kind" json:"kind"`
	Status            string               `bson:"status" json:"status"`
	Progress          string               `bson:"progress" json:"progress"`
	IsTop             bool                 `bson:"is_top" json:"is_top"`
	PinnedAt          *time.Time           `bson:"pinned_at,omitempty" json:"-"`
	SortOrder         int64                `bson:"sort_order" json:"sort_order"`
	ArticleIDs        []primitive.ObjectID `bson:"article_ids" json:"-"`
	Revision          int64                `bson:"revision" json:"revision"`
	CreatedAt         time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time            `bson:"updated_at" json:"updated_at"`
}

type ColumnQuery struct {
	Page, PageSize        int64
	Keyword, Kind, Status string
}

type CreateColumnRequest struct {
	Name              string   `json:"name"`
	Slug              string   `json:"slug"`
	Cover             string   `json:"cover"`
	Summary           string   `json:"summary"`
	Description       string   `json:"description"`
	DescriptionFormat string   `json:"description_format"`
	ArticleIDs        []string `json:"article_ids"`
	Kind              string   `json:"kind"`
	Status            string   `json:"status"`
	Progress          string   `json:"progress"`
	IsTop             bool     `json:"is_top"`
	SortOrder         int64    `json:"sort_order"`
}

type ColumnMetadataPatch struct {
	Name              *string `json:"name"`
	Cover             *string `json:"cover"`
	Summary           *string `json:"summary"`
	Description       *string `json:"description"`
	DescriptionFormat *string `json:"description_format"`
	Kind              *string `json:"kind"`
	Status            *string `json:"status"`
	Progress          *string `json:"progress"`
	IsTop             *bool   `json:"is_top"`
	SortOrder         *int64  `json:"sort_order"`
	MoveToTop         bool    `json:"move_to_top"`
}

type UpdateColumnRequest struct {
	ColumnMetadataPatch
	Slug       *string   `json:"slug"`
	ArticleIDs *[]string `json:"article_ids"`
	Revision   *int64    `json:"revision"`
}

type ReplaceColumnArticlesRequest struct {
	ArticleIDs *[]string `json:"article_ids"`
	Revision   int64     `json:"revision"`
}

// Public DTOs deliberately exclude stored membership IDs and article content.
type ColumnPublic struct {
	ID                primitive.ObjectID `json:"id"`
	Name              string             `json:"name"`
	Slug              string             `json:"slug"`
	Cover             string             `json:"cover"`
	Summary           string             `json:"summary"`
	Description       string             `json:"description"`
	DescriptionFormat string             `json:"description_format"`
	Kind              string             `json:"kind"`
	Progress          string             `json:"progress"`
	IsTop             bool               `json:"is_top"`
	SortOrder         int64              `json:"sort_order"`
	ArticleCount      int64              `json:"article_count"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

type ColumnAdmin struct {
	ColumnPublic
	Status            string `json:"status"`
	Revision          int64  `json:"revision"`
	TotalArticleCount int64  `json:"total_article_count"`
}

type ColumnArticleRecord struct {
	ID          primitive.ObjectID `bson:"_id"`
	Title       string             `bson:"title"`
	Slug        string             `bson:"slug"`
	Cover       string             `bson:"cover"`
	Status      string             `bson:"status"`
	Hidden      bool               `bson:"hidden"`
	DeletedAt   *time.Time         `bson:"deleted_at"`
	IsEncrypted bool               `bson:"is_encrypted"`
}

type ColumnArticleEntry struct {
	ID          primitive.ObjectID `json:"id"`
	Title       string             `json:"title"`
	Slug        string             `json:"slug"`
	Cover       string             `json:"cover"`
	IsEncrypted bool               `json:"is_encrypted"`
	Position    int64              `json:"position"`
	Status      string             `json:"status,omitempty"`
	Hidden      bool               `json:"hidden,omitempty"`
	Missing     bool               `json:"missing,omitempty"`
}

type ColumnDirectory struct {
	List     []ColumnArticleEntry `json:"list"`
	Total    int64                `json:"total"`
	Page     int64                `json:"page"`
	PageSize int64                `json:"page_size"`
}

type ColumnAdminDirectory struct {
	ColumnDirectory
	ArticleIDs []primitive.ObjectID `json:"article_ids"`
	Revision   int64                `json:"revision"`
}

type ColumnNavigation struct {
	Column        ColumnPublic        `json:"column"`
	Position      int64               `json:"position"`
	Total         int64               `json:"total"`
	DirectoryPage int64               `json:"directory_page"`
	PrevArticle   *ColumnArticleEntry `json:"prev_article"`
	NextArticle   *ColumnArticleEntry `json:"next_article"`
}
