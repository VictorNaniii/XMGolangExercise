# Makefile for Company Management Microservice

.PHONY: help build run test lint docker-up docker-down migrate-up migrate-down migrate-status clean test-api token

# Load environment variables from .env file
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Construct DATABASE_URL from .env variables
DATABASE_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

help:
	@echo "Available commands:"
	@echo "  make build         - Build the application"
	@echo "  make run           - Run the application locally"
	@echo "  make test          - Run tests"
	@echo "  make test-api      - Run API integration tests"
	@echo "  make token         - Generate JWT token for testing"
	@echo "  make lint          - Run linter"
	@echo "  make docker-up     - Start all services with Docker"
	@echo "  make docker-down   - Stop all Docker services"
	@echo "  make migrate-up    - Run database migrations"
	@echo "  make migrate-down  - Rollback last migration"
	@echo "  make migrate-status- Show migration status"
	@echo "  make clean         - Clean build artifacts"

build:
	go build -o bin/api cmd/api/main.go

run:
	go run cmd/api/main.go

test:
	go test -v -cover ./...

test-api:
	bash scripts/test-api.sh

token:
	go run scripts/generate-token.go

lint:
	golangci-lint run

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose up --build -d

migrate-up:
	@echo "Running migrations with DATABASE_URL=$(DATABASE_URL)"
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	@echo "Rolling back migration with DATABASE_URL=$(DATABASE_URL)"
	goose -dir migrations postgres "$(DATABASE_URL)" down

migrate-status:
	@echo "Checking migration status with DATABASE_URL=$(DATABASE_URL)"
	goose -dir migrations postgres "$(DATABASE_URL)" status

migrate-create:
	@read -p "Enter migration name: " name; \
	goose -dir migrations create $$name sql

clean:
	rm -rf bin/
	go clean
