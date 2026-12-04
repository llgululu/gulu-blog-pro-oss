package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const NavMenuCollection = "nav_menus"

type NavMenu struct {
	ID        primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Label     string              `bson:"label" json:"label"`
	Type      string              `bson:"type" json:"type"`        // "internal" | "external" | "anchor"
	URL       string              `bson:"url" json:"url"`
	Target    string              `bson:"target" json:"target"`    // "_self" | "_blank"
	ParentID  *primitive.ObjectID `bson:"parent_id" json:"parent_id"`
	SortOrder int                 `bson:"sort_order" json:"sort_order"`
	Icon      string              `bson:"icon" json:"icon"`
	CreatedAt time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time           `bson:"updated_at" json:"updated_at"`
}

type CreateNavMenuRequest struct {
	Label     string `json:"label" binding:"required"`
	Type      string `json:"type" binding:"required"`
	URL       string `json:"url" binding:"required"`
	Target    string `json:"target"`
	ParentID  string `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
	Icon      string `json:"icon"`
}

type ReorderItem struct {
	ID       string `json:"id" binding:"required"`
	ParentID string `json:"parent_id"`
	SortOrder int   `json:"sort_order"`
}

type ReorderNavMenuRequest struct {
	Items []ReorderItem `json:"items" binding:"required"`
}

type NavMenuTreeItem struct {
	ID        primitive.ObjectID   `json:"id"`
	Label     string               `json:"label"`
	Type      string               `json:"type"`
	URL       string               `json:"url"`
	Target    string               `json:"target"`
	Icon      string               `json:"icon"`
	SortOrder int                  `json:"sort_order"`
	Children  []NavMenuTreeItem    `json:"children"`
}
