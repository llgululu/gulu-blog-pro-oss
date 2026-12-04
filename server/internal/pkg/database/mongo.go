package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// db is the package-level mongo.Database instance.
var db *mongo.Database

// Connect establishes a connection to MongoDB using the provided URI and
// database name. It configures a connection pool with a maximum size of 100
// and a socket timeout of 30 seconds.
func Connect(ctx context.Context, uri, dbName string) error {
	clientOptions := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(100).
		SetSocketTimeout(30 * time.Second)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the primary to verify the connection.
	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db = client.Database(dbName)
	return nil
}

// GetDB returns the initialized mongo.Database instance.
// Connect must be called before calling GetDB.
func GetDB() *mongo.Database {
	return db
}

// Disconnect closes the MongoDB client connection. It should be called
// during application shutdown.
func Disconnect(ctx context.Context) error {
	if db == nil {
		return nil
	}
	return db.Client().Disconnect(ctx)
}
