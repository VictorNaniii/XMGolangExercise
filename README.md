# Company Management Service

RESTful API for managing companies. Built with Go, uses PostgreSQL and Kafka.

## Requirements

- Go 1.25+
- Docker & Docker Compose

## Quick Start

- Generate a JWT secret and add it to `.env`:
```bash
# Mac/Linux
openssl rand -base64 32

# Windows PowerShell
[Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))
```

Start everything:
```bash
docker-compose up --build
```

## Migrations
```bash
make migrate-up      # Apply migrations
make migrate-down    # Rollback last one
make migrate-status  # Check status
make migrate-create  # Create new migration
```

## API

### Auth

Most endpoints need a JWT token:
```bash
make token
```

### Endpoints

- **GET /api/v1/companies/{id}** - Get company (public)
- **POST /api/v1/companies** - Create company (auth required)
- **PATCH /api/v1/companies/{id}** - Update company (auth required)
- **DELETE /api/v1/companies/{id}** - Delete company (auth required)

### Company Format
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "TechCorp",
  "description": "A tech company",
  "employees_amount": 100,
  "registered": true,
  "type": "Corporations"
}
```

**Types:** `Corporations`, `NonProfit`, `Cooperative`, `Sole Proprietorship`

**Limits:** Name max 15 chars (unique), description max 3000 chars.

## Linting
```bash
golangci-lint run
```

## Kafka Events

Publishes events on create/update/delete:
```json
{
  "type": "company.created",
  "payload": {
    "id": "550e8400-...",
    "name": "TechCorp",
    "employees_amount": 100
  }
}
```

Events go to `company-events` topic (configurable via KAFKA_TOPIC).