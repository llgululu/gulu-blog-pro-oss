package model

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const SiteConfigCollection = "site_config"

type SiteConfig struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Key       string             `bson:"key" json:"key"`
	Value     string             `bson:"value" json:"value"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

// SiteConfigPublic is the filtered public-facing site config.
type SiteConfigPublic struct {
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Avatar      string `json:"avatar"`
	Keywords    string `json:"keywords"`
	Favicon     string `json:"favicon"`
	Footer      string `json:"footer"`
	SocialLinks string `json:"social_links"` // JSON string
	FriendLinks string `json:"friend_links"` // JSON string
}
