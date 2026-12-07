# bookstore-api

A books REST API on Gin with an in-memory store (protected by `sync.RWMutex`).

## Setup

```bash
git clone https://github.com/bhagyanshgarg/bookstore-api.git && cd bookstore-api
go vet ./...
go test -race ./...
go run -race ./cmd/api   # listens on :8080
```

## Routes

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/ping` | 200 `pong` | |
| GET | `/api/v1/books[?author=]` | 200 | |
| GET | `/api/v1/books/:id` | 200 | 400 bad id, 404 |
| POST | `/api/v1/books` | 201 | 400 invalid body |
| PUT | `/api/v1/books/:id` | 200 | 400, 404 |
| DELETE | `/api/v1/books/:id` | 204 | 404 |

Everything under `/api/v1` carries an `X-Response-Time` header; `/ping` does not.

```bash
curl -X POST -H 'Content-Type: application/json' \
  -d '{"title":"Go","author":"Pike","price":10}' localhost:8080/api/v1/books
```
