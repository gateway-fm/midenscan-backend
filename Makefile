.PHONY: help build run test clean generate migrate-up migrate-down docker-up docker-down lint fmt vet tools e2e

BINARY_NAME=midenscan-backend
DOCKER_COMPOSE=docker-compose
MIGRATIONS_DIR=./db
MIGRATIONS_IMAGE=midenscan-migrations
TOOLS_DIR=./bin

help:
	@echo "Available commands:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application"
	@echo "  make test            - Run tests"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make generate        - Generate GraphQL code"
	@echo "  make migrate-up      - Run database migrations up"
	@echo "  make migrate-down    - Run database migrations down"
	@echo "  make docker-up       - Start docker containers"
	@echo "  make docker-down     - Stop docker containers"
	@echo "  make lint            - Run linter"
	@echo "  make fmt             - Format code"
	@echo "  make vet             - Run go vet"
	@echo "  make dev             - Run in development mode"
	@echo "  make tools           - Install tools to ./bin"
	@echo "  make e2e             - Perform E2E tests"

tools:
	@echo "Installing tools to $(TOOLS_DIR)..."
	@mkdir -p $(TOOLS_DIR)
	@GOBIN=$(CURDIR)/bin go install github.com/99designs/gqlgen@latest
	@GOBIN=$(CURDIR)/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

build:
	@echo "Building..."
	@go build -o bin/$(BINARY_NAME) cmd/main.go

run: build
	@echo "Running..."
	@./bin/$(BINARY_NAME)

dev:
	@echo "Running in development mode..."
	@go run cmd/main.go

test:
	@echo "Running tests..."
	@go test ./...

test-coverage: test
	@go tool cover -html=coverage.out

clean:
	@echo "Cleaning..."
	@rm -f bin/$(BINARY_NAME)
	@rm -f coverage.out
	@go clean

clean-all: clean
	@echo "Cleaning all including tools..."
	@rm -rf bin/

generate: tools
	@echo "Generating GraphQL code..."
	@$(TOOLS_DIR)/gqlgen generate

migrate-up:
	@echo "Ensuring database exists..."
	@db_name=$$(echo "$(DB_CONN)" | sed -E 's#.*/([^/?]+).*#\1#'); \
	  base_url=$$(echo "$(DB_CONN)" | sed -E 's#(postgresq?l?://[^/]+/)([^?]+)(.*)#\1postgres\3#'); \
	  if ! psql "$$base_url" -tc "SELECT 1 FROM pg_database WHERE datname='$$db_name'" | grep -q 1; then \
	    echo "Database $$db_name not found. Creating..."; \
	    psql "$$base_url" -c "CREATE DATABASE \"$$db_name\""; \
	  else \
	    echo "Database $$db_name already exists."; \
	  fi
	@echo "Building migration image..."
	@docker build -f $(MIGRATIONS_DIR)/Dockerfile -t $(MIGRATIONS_IMAGE) $(MIGRATIONS_DIR)
	@echo "Running migrations up..."
	@MIGRATE_CONN=$$(echo "$(DB_CONN)" | sed -E 's#(postgresq?l?://[^@]+@)(localhost|127\\.0\\.0\\.1)#\1host.docker.internal#'); \
		if ! echo "$$MIGRATE_CONN" | grep -q '?'; then \
			MIGRATE_CONN="$$MIGRATE_CONN?sslmode=disable"; \
		fi; \
		echo "Using migration connection: $$MIGRATE_CONN"; \
		docker run --rm -e POSTGRES_URL="$$MIGRATE_CONN" $(MIGRATIONS_IMAGE) up

migrate-down:
	@echo "Rolling back migrations..."
	@psql $(DB_CONN) -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

docker-up:
	@echo "Starting docker containers..."
	@$(DOCKER_COMPOSE) up -d

docker-down:
	@echo "Stopping docker containers..."
	@$(DOCKER_COMPOSE) down

docker-logs:
	@$(DOCKER_COMPOSE) logs -f

lint:
	@echo "Running linter..."
	@$(TOOLS_DIR)/golangci-lint run

fmt:
	@echo "Formatting code..."
	@go fmt ./...

vet:
	@echo "Running go vet..."
	@go vet ./...

tidy:
	@echo "Tidying go.mod..."
	@go mod tidy

deps:
	@echo "Downloading dependencies..."
	@go mod download

e2e:
	@read -p "Enter endpoint URL: " endpoint && \
		go clean -testcache && \
		go test ./tests/e2e -tags=e2e -v -endpoint=$$endpoint


all: clean deps tools generate fmt vet test build e2e

.DEFAULT_GOAL := help

