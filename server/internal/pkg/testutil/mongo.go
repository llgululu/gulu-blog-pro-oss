package testutil

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Mongo creates a disposable test database. It never reads application config.
func Mongo(t testing.TB) (context.Context, *mongo.Database) {
	t.Helper()
	uri := os.Getenv("GULU_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set GULU_TEST_MONGO_URI for isolated MongoDB integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if err = client.Ping(ctx, nil); err != nil {
		cancel()
		t.Fatal(err)
	}
	db := client.Database("gulu_columns_test_" + primitive.NewObjectID().Hex())
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := db.Drop(cleanup); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(cleanup); err != nil {
			t.Error(err)
		}
		cancel()
	})
	return ctx, db
}
