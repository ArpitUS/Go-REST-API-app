# go-mongo-api

A production-ready REST API written in **Go** (stdlib `net/http`) backed by **MongoDB**.

## Features
- Full CRUD for a **Products** resource
- Pagination (`?page=&limit=`)
- Request logging, CORS, and Content-Type middleware
- Graceful shutdown
- Clean layered architecture: `handlers → repository → MongoDB`
- Zero external web-framework dependency (pure stdlib router, Go 1.22+)
- Docker & Docker Compose ready

---

## Project Structure

```
go-mongo-api/
├── main.go                   # Entry point & graceful shutdown
├── config/
│   └── config.go             # Env-based configuration
├── database/
│   └── mongodb.go            # MongoDB connection
├── models/
│   └── product.go            # Structs & request types
├── repository/
│   └── product_repository.go # MongoDB CRUD operations
├── handlers/
│   └── product_handler.go    # HTTP handlers
├── middleware/
│   └── middleware.go         # Logger, CORS, Content-Type
├── routes/
│   └── routes.go             # Route registration
├── Dockerfile
└── docker-compose.yml
```

---

## Quick Start

### Option A — Docker Compose (recommended)

```bash
docker compose up --build
```

### Option B — Run locally

Requires Go 1.22+ and a running MongoDB instance.

```bash
# Install dependencies
go mod tidy

# Set environment variables (optional – defaults shown)
export MONGO_URI=mongodb://localhost:27017
export DB_NAME=productsdb
export PORT=8080

# Run
go run .
```

---

## Environment Variables

| Variable    | Default                      | Description          |
|-------------|------------------------------|----------------------|
| `MONGO_URI` | `mongodb://localhost:27017`  | MongoDB connection   |
| `DB_NAME`   | `productsdb`                 | Database name        |
| `PORT`      | `8080`                       | HTTP listen port     |

---

## API Reference

Base URL: `http://localhost:8080/api/v1`

### Health Check

```
GET /health
```

**Response**
```json
{ "status": "ok", "service": "go-mongo-api" }
```

---

### List Products

```
GET /products?page=1&limit=10
```

**Response**
```json
{
  "data": [ { "id": "...", "name": "Widget", ... } ],
  "total": 42,
  "page": 1,
  "limit": 10
}
```

---

### Get Product

```
GET /products/:id
```

---

### Create Product

```
POST /products
Content-Type: application/json

{
  "name":        "Widget Pro",
  "description": "A really great widget",
  "price":       29.99,
  "category":    "electronics",
  "stock":       100
}
```

**Response** `201 Created`
```json
{
  "message": "product created successfully",
  "data": { "id": "664abc...", "name": "Widget Pro", ... }
}
```

---

### Update Product

```
PUT /products/:id
Content-Type: application/json

{ "price": 24.99, "stock": 80 }
```

---

### Delete Product

```
DELETE /products/:id
```

**Response**
```json
{ "message": "product deleted successfully" }
```

---

## cURL Examples

```bash
# Create
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Gadget","description":"Cool gadget","price":49.99,"category":"tech","stock":25}'

# List (page 1, 5 per page)
curl "http://localhost:8080/api/v1/products?page=1&limit=5"

# Get by ID
curl http://localhost:8080/api/v1/products/<id>

# Update price
curl -X PUT http://localhost:8080/api/v1/products/<id> \
  -H "Content-Type: application/json" \
  -d '{"price":39.99}'

# Delete
curl -X DELETE http://localhost:8080/api/v1/products/<id>
```
