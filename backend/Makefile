.PHONY: help build run test lint clean migrate-up migrate-down migrate-create seed docker-build docker-run

# Variables
APP_NAME=autoparts-server
MAIN_PATH=./cmd/server
MIGRATIONS_PATH=./migrations
DB_URL?=postgres://admin:secure_password@localhost:5432/autoparts?sslmode=disable

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ============================================================================
# Development
# ============================================================================

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

build: ## Build the server
	@echo "Building server..."
	@go build -o bin/$(APP_NAME) $(MAIN_PATH)/main.go
	@echo "Build complete: bin/$(APP_NAME)"

run: ## Run the server
	@echo "Starting server..."
	@go run $(MAIN_PATH)/main.go

dev: ## Run with hot reload (requires air)
	@echo "Starting server with hot reload..."
	@air

# ============================================================================
# Testing
# ============================================================================

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -cover ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	@go test -v -tags=integration ./...

benchmark: ## Run benchmarks
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# ============================================================================
# Code Quality
# ============================================================================

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run --timeout=5m

fmt: ## Format code
	@echo "Formatting code..."
	@gofmt -w .
	@goimports -w .

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

# ============================================================================
# Database Migrations
# ============================================================================

migrate-install: ## Install migrate tool
	@echo "Installing migrate..."
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate-up: ## Apply all migrations
	@echo "Applying migrations..."
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" -verbose up

migrate-down: ## Rollback last migration
	@echo "Rolling back last migration..."
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" -verbose down 1

migrate-force: ## Force migration version (usage: make migrate-force VERSION=1)
	@echo "Forcing migration version $(VERSION)..."
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" force $(VERSION)

migrate-version: ## Show current migration version
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" version

migrate-create: ## Create new migration (usage: make migrate-create NAME=create_users_table)
	@echo "Creating migration: $(NAME)..."
	@migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(NAME)

# ============================================================================
# Database
# ============================================================================

db-reset: ## Reset database (drop + migrate)
	@echo "Resetting database..."
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" drop -f
	@make migrate-up
	@echo "Database reset complete"

seed: ## Load seed data
	@echo "Loading seed data..."
	@go run scripts/seed/main.go

db-console: ## Connect to database console
	@psql "$(DB_URL)"

# ============================================================================
# Docker
# ============================================================================

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	@docker run -p 8080:8080 --env-file .env $(APP_NAME):latest

docker-compose-up: ## Start all services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d

docker-compose-down: ## Stop all services
	@echo "Stopping services..."
	@docker-compose down

docker-compose-logs: ## View logs
	@docker-compose logs -f

# ============================================================================
# Clean
# ============================================================================

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@go clean -cache -testcache
	@echo "Clean complete"

# ============================================================================
# Install Tools
# ============================================================================

install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "Tools installed"

# ============================================================================
# Info
# ============================================================================

info: ## Show project info
	@echo "Project: AutoParts Platform"
	@echo "Go version: $(shell go version)"
	@echo "Database URL: $(DB_URL)"
	@echo "Migrations path: $(MIGRATIONS_PATH)"