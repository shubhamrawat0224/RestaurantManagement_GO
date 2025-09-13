package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func DBinstance() *mongo.Client {
    MongoDB := "mongodb://localhost:27017"
    fmt.Println("MongoDB URI:", MongoDB)

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Use mongo.Connect directly
    client, err := mongo.Connect(ctx, options.Client().ApplyURI(MongoDB))
    if err != nil {
        log.Fatal("MongoDB connection error:", err)
    }

    // Check the connection
    if err := client.Ping(ctx, nil); err != nil {
        log.Fatal("MongoDB ping failed:", err)
    }

    fmt.Println("✅ Connected to MongoDB")
    return client
}

// Global client
var Client *mongo.Client = DBinstance()

func OpenCollection(client *mongo.Client, collectionName string) *mongo.Collection {
    return client.Database("restaurant").Collection(collectionName)
}
