package mongo

import (
	"context"
	"time"

	"github.com/mineamihai2001/mangiare/lib/env"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const defaultConnectTimeout = 10 * time.Second

// Connect creates a MongoDB client using environment configuration
// and verifies connectivity with a ping.
func Connect(ctx context.Context) (*mongo.Client, error) {
	cfg := env.Config

	clientOptions := options.Client().ApplyURI(cfg.MongoURI)
	if cfg.MongoUser != "" && cfg.MongoPassword != "" {
		clientOptions.SetAuth(options.Credential{
			Username: cfg.MongoUser,
			Password: cfg.MongoPassword,
		})
	}

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, defaultConnectTimeout)
	defer cancel()

	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	return client, nil
}

// Database returns the configured Mongo database handle.
func Database(client *mongo.Client) *mongo.Database {
	return client.Database(env.Config.MongoDatabase)
}

