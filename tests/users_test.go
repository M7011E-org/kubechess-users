package tests

import (
	"context"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/M7011E-org/kubechess-users/src/users"
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestGetRating(t *testing.T) {
	app := fiber.New()
	app.Get("/api/users/:username/rating", users.GetRating(func(_ context.Context, name string) (users.User, error) {
		if name == "magnus" {
			return users.User{Username: "magnus", Rating: 2830, GamesPlayed: 10}, nil
		}
		return users.User{}, mongo.ErrNoDocuments
	}))

	cases := []struct {
		path, body string
		status     int
	}{
		{"/api/users/magnus/rating", `{"rating":2830,"username":"magnus"}`, 200},
		{"/api/users/nobody/rating", "Not Found", 404},
	}
	for _, tc := range cases {
		resp, err := app.Test(httptest.NewRequest("GET", tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != tc.status || string(body) != tc.body {
			t.Errorf("%s: got %d %s, want %d %s", tc.path, resp.StatusCode, body, tc.status, tc.body)
		}
	}
}
