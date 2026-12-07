# bookstore-api

A books and authors REST API on Gin, stored in PostgreSQL with GORM.

## Setup

```bash
# PostgreSQL in Docker (host port 5433, so it does not clash with a local Postgres)
docker run -d --name bookstore-pg \
  -e POSTGRES_USER=bookstore -e POSTGRES_PASSWORD=bookstore -e POSTGRES_DB=bookstore \
  -p 5433:5432 postgres:16-alpine

git clone https://github.com/bhagyanshgarg/bookstore-api.git && cd bookstore-api
go vet ./...
go run ./cmd/api   # migrates the tables, listens on :8080
```

The connection string comes from `DATABASE_URL` (default: the container above).
Tests that need the database run when `TEST_DATABASE_URL` is set; otherwise they are skipped:

```bash
TEST_DATABASE_URL="host=localhost user=bookstore password=bookstore dbname=bookstore port=5433 sslmode=disable" \
  go test -race ./...   # this empties the books and authors tables
```

## Routes

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/ping` | 200 `pong` | |
| POST | `/api/v1/authors` | 201 | 400 |
| GET | `/api/v1/authors/:id` | 200, with their `books` | 400, 404 |
| GET | `/api/v1/books[?author=<name>]` | 200 | |
| GET | `/api/v1/books/:id` | 200, with its `author` | 400, 404 |
| POST | `/api/v1/books` | 201 | 400 (also for an unknown `author_id`) |
| PUT | `/api/v1/books/:id` | 200 | 400, 404 |
| DELETE | `/api/v1/books/:id` | 204 | 404 |

Everything under `/api/v1` carries an `X-Response-Time` header; `/ping` does not.

```bash
curl -X POST -H 'Content-Type: application/json' -d '{"name":"Rob Pike"}' localhost:8080/api/v1/authors
curl -X POST -H 'Content-Type: application/json' \
  -d '{"title":"Go","author_id":1,"price":10}' localhost:8080/api/v1/books
curl localhost:8080/api/v1/authors/1
```
