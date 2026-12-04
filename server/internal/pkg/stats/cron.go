package stats

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/mongo"
)

// StartCron starts a simple daily cron job that aggregates yesterday's stats
// at 2:00 AM. It blocks until ctx is cancelled.
func StartCron(ctx context.Context, db *mongo.Database) {
	go func() {
		for {
			now := time.Now()
			next := time.Date(now.Year(), now.Month(), now.Day()+1, 2, 0, 0, 0, now.Location())
			timer := time.NewTimer(next.Sub(now))

			select {
			case <-ctx.Done():
				timer.Stop()
				log.Info().Msg("Stats cron stopped")
				return
			case <-timer.C:
				if err := RunAggregationForYesterday(ctx, db); err != nil {
					log.Error().Err(err).Msg("Failed to aggregate daily stats")
				} else {
					log.Info().Msg("Daily stats aggregation completed")
				}
			}
		}
	}()

	log.Info().Msg("Stats cron scheduled (daily at 02:00)")
}
