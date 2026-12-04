package stats

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/baidupush"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

// StartScheduledPublisher launches a background ticker that promotes articles
// whose scheduled publish time has passed from "scheduled" to "published".
// It checks once on startup (to catch anything due while the server was down)
// and then every minute until ctx is cancelled.
func StartScheduledPublisher(ctx context.Context, db *mongo.Database, configRepo *repository.SiteConfigRepository) {
	coll := db.Collection(model.ArticleCollection)

	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		publishDue(ctx, coll, configRepo)
		for {
			select {
			case <-ctx.Done():
				log.Info().Msg("Scheduled publisher stopped")
				return
			case <-ticker.C:
				publishDue(ctx, coll, configRepo)
			}
		}
	}()

	log.Info().Msg("Scheduled publisher started (every 1m)")
}

func publishDue(ctx context.Context, coll *mongo.Collection, configRepo *repository.SiteConfigRepository) {
	now := time.Now()
	res, err := coll.UpdateMany(ctx,
		bson.M{
			"status":     "scheduled",
			"publish_at": bson.M{"$ne": nil, "$lte": now},
			"deleted_at": nil,
		},
		bson.M{"$set": bson.M{"status": "published", "updated_at": now}},
	)
	if err != nil {
		log.Error().Err(err).Msg("Scheduled publish check failed")
		return
	}
	if res.ModifiedCount > 0 {
		log.Info().Int64("count", res.ModifiedCount).Msg("Published scheduled articles")
		// 定时发布成功的文章推送百度收录（重新查出 slug）
		var published []struct {
			Slug string `bson:"slug"`
		}
		if cursor, err := coll.Find(ctx, bson.M{
			"status": "published", "updated_at": now, "deleted_at": nil,
		}, options.Find().SetProjection(bson.M{"slug": 1})); err == nil {
			cursor.All(ctx, &published)
			cursor.Close(ctx)
			slugs := make([]string, 0, len(published))
			for _, a := range published {
				slugs = append(slugs, a.Slug)
			}
			if len(slugs) > 0 {
				baidupush.PushAsync(configRepo, slugs...)
			}
		}
	}
}
