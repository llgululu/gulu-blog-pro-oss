package stats

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/mongo"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/middleware"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

const (
	batchSize     = 100
	flushInterval = 5 * time.Second
)

// StartWorker starts a background goroutine that consumes AccessLogChan and
// batch-writes to MongoDB. It stops when ctx is cancelled.
func StartWorker(ctx context.Context, db *mongo.Database) {
	coll := db.Collection(model.AccessLogCollection)

	go func() {
		batch := make([]interface{}, 0, batchSize)
		ticker := time.NewTicker(flushInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				// Flush remaining before exit.
				if len(batch) > 0 {
					flush(ctx, coll, batch)
				}
				log.Info().Int("remaining", len(batch)).Msg("Stats worker stopped")
				return

			case entry := <-middleware.AccessLogChan:
				batch = append(batch, entry)
				if len(batch) >= batchSize {
					batch = flush(ctx, coll, batch)
				}

			case <-ticker.C:
				if len(batch) > 0 {
					batch = flush(ctx, coll, batch)
				}
			}
		}
	}()

	log.Info().Msg("Stats worker started")
}

func flush(ctx context.Context, coll *mongo.Collection, batch []interface{}) []interface{} {
	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := coll.InsertMany(writeCtx, batch)
	if err != nil {
		log.Error().Err(err).Int("count", len(batch)).Msg("Failed to flush access logs")
	} else {
		log.Debug().Int("count", len(batch)).Msg("Flushed access logs")
	}
	return batch[:0]
}
