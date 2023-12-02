# Crypto Price Alert Service

A REST API service that tracks cryptocurrency prices and notifies users when price alert conditions are met. Prices are fetched periodically from the [CoinGecko API](https://www.coingecko.com/en/api), and active alerts are evaluated concurrently using a worker pool.

## Features

- Supported coins listing
- Create, list, and delete price alerts
- Background price checker (every 1 minute)
- Concurrent alert evaluation with a 10-worker pool
- Alert statistics endpoint
- PostgreSQL persistence with GORM
- Dockerized deployment

## Tech Stack

- **Go 1.22+**
- **Gin** — HTTP router
- **GORM** — PostgreSQL ORM
- **Testify** — testing assertions
- **Docker / Docker Compose**

## Quick Start

### Prerequisites

- Docker and Docker Compose

### Run with Docker

```bash
docker-compose up --build
```

The API will be available at `http://localhost:8080`.

### Run locally (without Docker)

1. Start PostgreSQL and create a database named `price_tracker`.
2. Set environment variables (optional):

```bash
export DATABASE_URL="host=localhost user=postgres password=postgres dbname=price_tracker port=5432 sslmode=disable"
export PORT=8080
```

3. Run the server:

```bash
go run ./cmd/server
```

## API Documentation

### Health Check

```
GET /health
```

### Get Supported Coins

```
GET /api/coins
```

**Response `200 OK`**

```json
[
  { "id": "bitcoin", "symbol": "BTC" },
  { "id": "ethereum", "symbol": "ETH" }
]
```

### Create Alert

```
POST /api/alerts
Content-Type: application/json
```

**Request**

```json
{
  "email": "user@example.com",
  "coin": "bitcoin",
  "target_price": 120000,
  "condition": "above"
}
```

`condition` must be `above` or `below`.

**Response `201 Created`**

```json
{
  "id": 1,
  "status": "created"
}
```

**Validation errors `400 Bad Request`**

```json
{ "error": "invalid coin" }
```

### List Alerts

```
GET /api/alerts
```

**Response `200 OK`**

```json
[
  {
    "id": 1,
    "coin": "bitcoin",
    "target_price": 120000,
    "condition": "above"
  }
]
```

### Delete Alert

```
DELETE /api/alerts/:id
```

**Response `200 OK`**

```json
{ "message": "deleted" }
```

**Not found `404 Not Found`**

```json
{ "error": "alert not found" }
```

### Alert Statistics (Bonus)

```
GET /api/stats
```

**Response `200 OK`**

```json
{
  "total_alerts": 120,
  "triggered_alerts": 45,
  "active_alerts": 75
}
```

## Example Usage

```bash
# List supported coins
curl http://localhost:8080/api/coins

# Create an alert
curl -X POST http://localhost:8080/api/alerts \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","coin":"bitcoin","target_price":120000,"condition":"above"}'

# List alerts
curl http://localhost:8080/api/alerts

# Get stats
curl http://localhost:8080/api/stats

# Delete alert
curl -X DELETE http://localhost:8080/api/alerts/1
```

## Testing

```bash
go test ./...
```

Tests cover:

- Alert creation (HTTP handler)
- Input validation (email, coin, price, condition)
- Alert triggering logic (`above` / `below`)

## Design Decisions

### Layered architecture

The project follows a simple layered structure:

- `handler` — HTTP transport and request/response mapping
- `validator` — input validation, kept separate from handlers for testability
- `repository` — database access via GORM
- `checker` — background price polling and alert evaluation
- `worker` — reusable worker pool for bounded concurrency

This keeps HTTP concerns, business rules, and persistence clearly separated.

### Worker pool for alert checking

Active alerts are evaluated concurrently with a fixed pool of 10 workers. Jobs are pushed to a channel; workers consume jobs and send results to a result channel. This satisfies the concurrency requirement while avoiding unbounded goroutine creation when many alerts exist.

### Coin list

Supported coins are hardcoded in `internal/coins` for fast validation and predictable API responses. CoinGecko is used only for live price data, reducing external dependency on coin metadata endpoints.

### Alert triggering

An alert triggers when:

- `above`: current price **>** target price
- `below`: current price **<** target price

Equality does not trigger an alert. Triggered alerts are marked with `is_triggered = true` and `triggered_at` timestamp; they are excluded from future checks.

### Database schema

| Column        | Type      | Description                    |
|---------------|-----------|--------------------------------|
| id            | serial    | Primary key                    |
| email         | text      | User email for notification    |
| coin          | text      | CoinGecko coin id              |
| target_price  | float     | Price threshold                |
| condition     | text      | `above` or `below`             |
| is_triggered  | boolean   | Whether alert has fired        |
| created_at    | timestamp | Alert creation time            |
| triggered_at  | timestamp | When alert was triggered       |

GORM auto-migration runs on startup for simplicity in this assessment project.

### Configuration

Environment variables allow tuning without code changes:

| Variable               | Default                                      | Description              |
|------------------------|----------------------------------------------|--------------------------|
| `PORT`                 | `8080`                                       | HTTP port                |
| `DATABASE_URL`         | local PostgreSQL DSN                         | Database connection      |
| `PRICE_CHECK_INTERVAL` | `1m`                                         | Price fetch interval     |
| `WORKER_COUNT`         | `10`                                         | Alert checker workers    |
| `COINGECKO_URL`        | CoinGecko simple price API                   | Price API base URL       |

### Graceful shutdown

The server listens for `SIGINT`/`SIGTERM`, stops the background checker, and shuts down the HTTP server with a timeout.

## Project Structure

```
.
├── cmd/server/          # Application entrypoint
├── internal/
│   ├── alert/           # Trigger logic
│   ├── checker/         # Background price checker
│   ├── coins/           # Supported coin definitions
│   ├── config/          # Environment configuration
│   ├── database/        # DB connection and migration
│   ├── handler/         # HTTP handlers
│   ├── model/           # Domain models
│   ├── repository/      # Data access
│   ├── validator/       # Request validation
│   └── worker/          # Worker pool
├── pkg/coingecko/       # CoinGecko HTTP client
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## License

MIT
