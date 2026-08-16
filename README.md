# Household Medicine API

A Gin + SQLite API for managing household medicine records.

## Requirements

- Go 1.26
- Gin
- SQLite via `modernc.org/sqlite`

## Run

```sh
go run ./cmd/server
```

The server listens on `http://localhost:18004` by default.

Configuration can be changed with environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `18004` | HTTP listen port |
| `DB_PATH` | `household-medicine.db` | SQLite database file |
| `NEAR_EXPIRY_DAYS` | `90` | Days threshold for automatic near-expiry marking |
| `GIN_MODE` | `release` | Gin mode |

## Test

```sh
go test ./...
```

## API

### Create medicine

```http
POST /api/v1/medicines
Content-Type: application/json

{
  "name": "Aspirin",
  "purpose": "Pain relief",
  "expiry_date": "2026-08-01",
  "storage_location": "Kitchen",
  "quantity": 3,
  "notes": "Take after food"
}
```

### List medicines

```http
GET /api/v1/medicines?location=Kitchen&page=1&page_size=10
```

Items are sorted by `expiry_date` ascending.

### Get medicine

```http
GET /api/v1/medicines/:id
```

### Update medicine

```http
PUT /api/v1/medicines/:id
Content-Type: application/json

{
  "name": "Aspirin",
  "purpose": "Pain relief",
  "expiry_date": "2026-08-01",
  "storage_location": "Bathroom",
  "quantity": 4,
  "notes": "Updated note",
  "is_near_expiry": false
}
```

### Delete medicine

```http
DELETE /api/v1/medicines/:id
```

### Modify stock

Use an absolute quantity:

```http
PATCH /api/v1/medicines/:id/stock
Content-Type: application/json

{"quantity": 7}
```

Or adjust by a delta:

```http
PATCH /api/v1/medicines/:id/stock
Content-Type: application/json

{"delta": -1}
```

### Mark near expiry

```http
PATCH /api/v1/medicines/:id/near-expiry
Content-Type: application/json

{"near_expiry": true}
```

## Project layout

```text
cmd/server/main.go
internal/config
internal/model
internal/repository
internal/service
internal/handler
internal/router
internal/middleware
migrations
```
