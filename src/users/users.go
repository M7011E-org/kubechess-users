package users

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type User struct {
	Username    string `bson:"username" json:"username"`
	Rating      int    `bson:"rating" json:"rating"`
	GamesPlayed int    `bson:"gamesPlayed" json:"gamesPlayed"`
}

// find is passed in so the handler can be tested without a database.
func GetRating(find func(context.Context, string) (User, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		u, err := find(c.Context(), c.Params("username"))
		if errors.Is(err, mongo.ErrNoDocuments) {
			return fiber.ErrNotFound
		}
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"username": u.Username, "rating": u.Rating})
	}
}

// gameResult is published to the "game.results" queue by the game service.
type gameResult struct {
	Username     string `json:"username"`
	RatingChange int    `json:"ratingChange"`
}

// ConsumeGameResults applies finished games to the user's rating and game count.
func ConsumeGameResults(conn *amqp.Connection, users *mongo.Collection) {
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("rabbitmq channel: %v", err)
	}
	q, err := ch.QueueDeclare("game.results", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("rabbitmq queue: %v", err)
	}
	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("rabbitmq consume: %v", err)
	}

	for m := range msgs {
		var r gameResult
		if err := json.Unmarshal(m.Body, &r); err != nil || r.Username == "" {
			log.Printf("dropping malformed game result: %s", m.Body)
			m.Nack(false, false)
			continue
		}
		res, err := users.UpdateOne(context.Background(),
			bson.M{"username": r.Username},
			bson.M{"$inc": bson.M{"rating": r.RatingChange, "gamesPlayed": 1}})
		if err != nil {
			// Exit without acking: RabbitMQ redelivers the message once the pod restarts.
			log.Fatalf("mongodb update: %v", err)
		}
		if res.MatchedCount == 0 {
			log.Printf("game result for unknown user %q", r.Username)
		}
		m.Ack(false)
	}
	// Channel closed means the broker connection dropped; restart to reconnect.
	log.Fatal("rabbitmq: consumer channel closed")
}
