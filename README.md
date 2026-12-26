# Workout API

I built this Go REST API while following [Master.dev’s The Complete Course for Building Backend Web Apps with Go](https://master.dev/courses/complete-go/). It lets users record workouts with ordered exercise entries. Anyone can browse workouts, and only the owner can edit or delete one.

## What I practiced

- Routing HTTP requests with Chi and validating JSON request bodies.
- Storing workouts and their entries in a single PostgreSQL transaction. If an entry fails validation, the whole write rolls back.
- Hashing passwords with bcrypt and issuing 24-hour bearer tokens. PostgreSQL stores a SHA-256 hash of each token.
- Running embedded Goose migrations on startup and writing table-driven tests for handlers, middleware and stores.

## Run locally

Install Go 1.27.1 or later and Docker with Compose. From the repository root, start PostgreSQL and wait for it to accept connections.

```sh
docker compose up -d db
until docker compose exec -T db pg_isready -U postgres; do sleep 1; done
go run .
```

The app connects to PostgreSQL on port 5432 and listens on port 8080. Use `go run . -port 8081` to change the HTTP port.

## Try a workout

Run these commands in a second terminal with `curl` and `jq` installed. Use a fresh username and email if you repeat the registration step.

```sh
base=http://localhost:8080
curl -fsS "$base/health"

curl -fsS "$base/users" -H 'Content-Type: application/json' \
  -d '{"username":"runner","email":"runner@example.com","password":"demo-password"}'

token=$(curl -fsS "$base/tokens/authentication" -H 'Content-Type: application/json' \
  -d '{"username":"runner","password":"demo-password"}' | jq -er '.token.token')
```

Each exercise entry needs exactly one of `reps` or `duration_seconds`. The server uses the bearer token to identify the workout owner.

```sh
id=$(curl -fsS "$base/workouts" -H "Authorization: Bearer $token" \
  -H 'Content-Type: application/json' -d '{
    "title": "Morning strength",
    "duration_minutes": 20,
    "entries": [
      {"exercise_name":"Squat","sets":3,"reps":10,"order_index":1},
      {"exercise_name":"Plank","sets":2,"duration_seconds":30,"order_index":2}
    ]
  }' | jq -er '.workout.id')

curl -fsS "$base/workouts/$id"
curl -fsS -X PUT "$base/workouts/$id" -H "Authorization: Bearer $token" \
  -H 'Content-Type: application/json' -d '{"duration_minutes":25}'
curl -fsS "$base/workouts"
curl -fsS -i -X DELETE "$base/workouts/$id" -H "Authorization: Bearer $token"
```

The update preserves omitted fields. Deleting the workout also removes its entries and returns `204 No Content`.

## Run the tests

The integration tests use a separate PostgreSQL instance on port 5433. Each test creates its own schema, runs migrations and drops the schema during cleanup.

```sh
docker compose -f docker-compose.test.yaml up -d test_db
until docker compose -f docker-compose.test.yaml exec -T test_db pg_isready -U postgres; do sleep 1; done
TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable' \
  go test -count=1 -race -cover ./...
```

Plain `go test ./...` skips database integration tests when the default test database is unavailable. Setting `TEST_DATABASE_URL` makes a connection failure fail the run.
