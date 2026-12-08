# kubechess-users

Users API for KubeChess (Go + Fiber): player ratings, games played and other user info. Backed by MongoDB, consumes game results from RabbitMQ.

## Run locally

```sh
docker compose up -d   # MongoDB + RabbitMQ
go run ./src
```

Seed a user and query it:

```sh
docker compose exec mongodb mongosh kubechess --eval \
  'db.users.insertOne({username: "magnus", rating: 1200, gamesPlayed: 0})'
curl localhost:8080/api/users/magnus/rating
# {"rating":1200,"username":"magnus"}
```

## API

| Method | Path                            | Description                        |
|--------|---------------------------------|------------------------------------|
| GET    | `/api/users/:username/rating`   | User's rating, 404 if unknown      |
| GET    | `/healthz`                      | Liveness/readiness probe           |

## Messaging

Consumes the durable queue `game.results`, messages like `{"username": "magnus", "ratingChange": 8}`: adds `ratingChange` to the user's rating and increments `gamesPlayed`.

## Configuration

| Env var     | Default                              |
|-------------|--------------------------------------|
| `MONGO_URI` | `mongodb://localhost:27017`          |
| `MONGO_DB`  | `kubechess`                          |
| `AMQP_URL`  | `amqp://guest:guest@localhost:5672/` |
| `PORT`      | `8080`                               |

## Deploy

Pushing to `main` builds `ghcr.io/m7011e-org/kubechess-users`, tagged with the commit SHA and `latest`. To deploy, set `image.tag` in `gitops/charts/users/values.yaml` to the commit SHA and push the gitops repo; Argo CD syncs it via the app-of-apps root.
