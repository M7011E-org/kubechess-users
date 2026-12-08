package main

import (
	"context"
	"log"
	"os"

	"github.com/M7011E-org/kubechess-users/src/users"
	"github.com/gofiber/fiber/v3"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	ctx := context.Background()

	client, err := mongo.Connect(options.Client().ApplyURI(env("MONGO_URI", "mongodb://localhost:27017")))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)
	coll := client.Database(env("MONGO_DB", "kubechess")).Collection("users")

	_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Fatalf("mongodb: %v", err)
	}

	conn, err := amqp.Dial(env("AMQP_URL", "amqp://guest:guest@localhost:5672/"))
	if err != nil {
		log.Fatalf("rabbitmq: %v", err)
	}
	defer conn.Close()
	go users.ConsumeGameResults(conn, coll)

	app := fiber.New()
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/api/users/:username/rating", users.GetRating(func(ctx context.Context, username string) (users.User, error) {
		var u users.User
		err := coll.FindOne(ctx, bson.M{"username": username}).Decode(&u)
		return u, err
	}))

	log.Fatal(app.Listen(":" + env("PORT", "8080")))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
