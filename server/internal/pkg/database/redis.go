package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// redisClient is the package-level redis.Client instance.
var redisClient *redis.Client

// ConnectRedis establishes a connection to Redis using the provided address,
// password, and database number. It pings the server to verify connectivity.
func ConnectRedis(ctx context.Context, addr, password string, db int) error {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return nil
}

// GetRedisClient returns the initialized redis.Client instance.
// ConnectRedis must be called before calling GetRedisClient.
func GetRedisClient() *redis.Client {
	return redisClient
}

// CloseRedis closes the Redis client connection. It should be called
// during application shutdown.
func CloseRedis() error {
	if redisClient == nil {
		return nil
	}
	return redisClient.Close()
}
