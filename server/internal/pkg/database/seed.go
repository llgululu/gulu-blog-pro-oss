package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"github.com/rs/zerolog/log"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

// SeedAdminUser creates the default admin user if no users exist.
func SeedAdminUser(ctx context.Context, db *mongo.Database, username, password string) error {
	coll := db.Collection(model.UserCollection)

	count, err := coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("failed to count users: %w", err)
	}
	if count > 0 {
		return nil // admin already exists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user := bson.M{
		"_id":           primitive.NewObjectID(),
		"username":      username,
		"password":      string(hashedPassword),
		"email":         "admin@gulu-blog.com",
		"avatar":        "",
		"role":          "admin",
		"refresh_token": "",
		"created_at":    time.Now(),
		"updated_at":    time.Now(),
	}

	_, err = coll.InsertOne(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to insert admin user: %w", err)
	}

	log.Info().Str("username", username).Msg("Admin user seeded successfully")
	return nil
}

// SeedNavMenus initializes empty navigation and adds a missing column entry on upgrade.
func SeedNavMenus(ctx context.Context, db *mongo.Database) error {
	coll := db.Collection(model.NavMenuCollection)

	count, err := coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("failed to count nav menus: %w", err)
	}
	if count > 0 {
		return ensureColumnNavMenu(ctx, db)
	}

	now := time.Now()
	defaults := []interface{}{
		bson.M{"label": "首页", "type": "internal", "url": "/", "target": "_self", "parent_id": nil, "sort_order": 1, "created_at": now, "updated_at": now},
		bson.M{"label": "文章", "type": "internal", "url": "/articles", "target": "_self", "parent_id": nil, "sort_order": 2, "created_at": now, "updated_at": now},
		bson.M{"label": "专栏", "type": "internal", "url": "/columns", "target": "_self", "parent_id": nil, "sort_order": 3, "created_at": now, "updated_at": now},
		bson.M{"label": "分类", "type": "internal", "url": "/categories", "target": "_self", "parent_id": nil, "sort_order": 4, "created_at": now, "updated_at": now},
		bson.M{"label": "标签", "type": "internal", "url": "/tags", "target": "_self", "parent_id": nil, "sort_order": 5, "created_at": now, "updated_at": now},
		bson.M{"label": "关于", "type": "internal", "url": "/about", "target": "_self", "parent_id": nil, "sort_order": 6, "created_at": now, "updated_at": now},
	}

	_, err = coll.InsertMany(ctx, defaults)
	if err != nil {
		return fmt.Errorf("failed to seed nav menus: %w", err)
	}

	log.Info().Int("count", len(defaults)).Msg("Default nav menus seeded successfully")
	return nil
}
