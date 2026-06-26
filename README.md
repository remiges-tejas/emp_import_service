# Employee Import Service

A Go REST API that imports employee data from an Excel file, stores it in MySQL, and caches it in Redis.

## Tech Stack

| Layer    | Technology |
|----------|-----------|
| HTTP     | Gin v1.9   |
| Database | MySQL 8.0  |
| Cache    | Redis 7    |
| Excel    | excelize v2 |

---

## Quick Start

### 1. Start MySQL and Redis with Podman

```bash
podman compose -f compose.yml up -d
```

Wait ~15 seconds for MySQL to finish initialising, then verify:

```bash
podman compose -f compose.yml ps        # both containers should show "healthy"
```

### 2. Run the server

```bash
go run ./cmd/server
```

The server starts on **http://localhost:8088** by default.

---

## Configuration

Copy `.env.example` to `.env` and adjust if needed, or set environment variables directly:

| Variable    | Default                                                              |
|-------------|----------------------------------------------------------------------|
| `MYSQL_DSN` | `appuser:apppass@tcp(localhost:3306)/employee_db?parseTime=true&charset=utf8mb4` |
| `REDIS_ADDR`| `localhost:6380`                                                     |
| `PORT`      | `8088`                                                               |

The server auto-creates the `employees` table on startup — no manual migration step needed.

---

## API Reference

### Import

#### `POST /api/v1/import/upload`

Upload an `.xlsx` file. Parsing and DB insertion run **asynchronously** — the endpoint returns immediately with a `job_id`.

**Request** — `multipart/form-data`

| Field | Type | Description |
|-------|------|-------------|
| `file` | file | `.xlsx` file with the required columns |

**Required column headers (exact order):**
`first_name`, `last_name`, `company_name`, `address`, `city`, `county`, `postal`, `phone`, `email`, `web`

**Response `202 Accepted`**
```json
{
  "success": true,
  "data": {
    "job_id": "550e8400-e29b-41d4-a716-446655440000",
    "message": "file accepted — import is running asynchronously"
  }
}
```

---

#### `GET /api/v1/import/status/:job_id`

Poll the import progress.

**Response `200 OK`**
```json
{
  "success": true,
  "data": {
    "id":        "550e8400-e29b-41d4-a716-446655440000",
    "status":    "completed",
    "total":     2000,
    "processed": 2000,
    "failed":    0
  }
}
```

`status` values: `queued` → `processing` → `completed` / `failed`

---

### Employees

#### `GET /api/v1/employees?page=1&limit=50`

Returns a paginated employee list. Served from Redis (5-minute TTL); falls back to MySQL on cache miss.

| Query param | Default | Max  |
|-------------|---------|------|
| `page`      | 1       | —    |
| `limit`     | 50      | 200  |

**Response `200 OK`**
```json
{
  "success": true,
  "data": {
    "employees":   [...],
    "total":       2000,
    "page":        1,
    "limit":       50,
    "total_pages": 40,
    "source":      "cache"
  }
}
```

---

#### `GET /api/v1/employees/:id`

Fetch a single employee. Tries Redis first, then MySQL.

---

#### `PATCH /api/v1/employees/:id`

Update one or more fields. Only fields present in the JSON body are modified (partial update).

**Request body**
```json
{
  "email": "new@example.com",
  "city":  "London"
}
```

After a successful update the individual record and the list cache are refreshed/invalidated.

---

#### `DELETE /api/v1/employees/:id`

Delete an employee. Returns `200` with a confirmation message. Clears the record and list from Redis.

---

## Testing with Postman / curl

```bash
# 1 — Import the provided Excel file
curl -X POST http://localhost:8088/api/v1/import/upload \
  -F "file=@Sample_Employee_data_xlsx\ (1).xlsx"

# 2 — Poll for status (replace JOB_ID)
curl http://localhost:8088/api/v1/import/status/JOB_ID

# 3 — List employees (page 2, 20 per page)
curl "http://localhost:8088/api/v1/employees?page=2&limit=20"

# 4 — Get a single employee
curl http://localhost:8088/api/v1/employees/1

# 5 — Update an employee
curl -X PATCH http://localhost:8088/api/v1/employees/1 \
  -H "Content-Type: application/json" \
  -d '{"email":"updated@example.com","city":"Manchester"}'

# 6 — Delete an employee
curl -X DELETE http://localhost:8088/api/v1/employees/1
```

---

## Project Structure

```
.
├── cmd/server/main.go              # Entry point — wires everything together
├── config/config.go                # Env-based configuration (reads from env vars)
├── db/
│   ├── migrations/                 # golang-migrate versioned SQL files
│   └── sqlc-gen/                   # sqlc-generated type-safe query code
├── internal/
│   ├── database/                   # MySQL + Redis connection helpers, cache ops
│   ├── dto/                        # Request/response data transfer types
│   ├── handler/                    # Gin HTTP handlers (import, employee)
│   ├── model/                      # Internal domain models (ImportJob)
│   ├── repository/                 # DB access layer (employee, import_job)
│   ├── routes/                     # Route registration
│   ├── service/                    # Business logic (import worker pool, CRUD)
│   └── utils/                      # Shared response helpers
├── pkg/common/batch.go             # Reusable chunked batch-insert executor
├── compose.yml
└── go.mod
```

## Dependencies

```
github.com/gin-gonic/gin v1.9.1          HTTP framework
github.com/go-sql-driver/mysql v1.7.1    MySQL driver
github.com/google/uuid v1.5.0            Job ID generation
github.com/redis/go-redis/v9 v9.3.0      Redis client
github.com/xuri/excelize/v2 v2.8.0       Excel parsing
github.com/joho/godotenv v1.5.1          .env file loading
```
