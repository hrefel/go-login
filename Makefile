# Makefile for Login Authentication Service

.PHONY: help build run test clean docker-up docker-down migrate

# Default target
help:
	@echo "Available commands:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-up   - Start PostgreSQL with Docker Compose"
	@echo "  docker-down - Stop PostgreSQL containers"
	@echo "  migrate     - Run database migrations"
	@echo "  dev         - Start database and run application"

# Build the application
build:
	go build -o bin/login-server cmd/server/main.go

# Run the application
run:
	go run main.go

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Start PostgreSQL with Docker Compose
docker-up:
	docker-compose up -d postgres
	@echo "Waiting for PostgreSQL to be ready..."
	@until docker-compose exec postgres pg_isready -U postgres -d poc_db >/dev/null 2>&1; do \
		sleep 1; \
	done
	@echo "PostgreSQL is ready!"

# Stop Docker containers
docker-down:
	docker-compose down

# Run database migrations
migrate: docker-up
	@echo "Running database migrations..."
	@sleep 2
	docker-compose exec postgres psql -U postgres -d poc_db -f /docker-entrypoint-initdb.d/001_create_users_table.sql || true
	docker-compose exec postgres psql -U postgres -d poc_db -f /docker-entrypoint-initdb.d/002_create_refresh_tokens_table.sql || true
	@echo "Migrations completed!"

# Development workflow - start database and run app
dev: docker-up
	@echo "Starting development server..."
	@sleep 3
	go run main.go

# Install dependencies
deps:
	go mod tidy
	go mod download