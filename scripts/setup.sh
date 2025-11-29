#!/bin/bash

# ============================================================================
# AUTOPARTS PLATFORM - Setup Script
# ============================================================================
# This script sets up the development environment for the project.
# Usage: ./scripts/setup.sh
# ============================================================================

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Functions
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

check_command() {
    if ! command -v $1 &> /dev/null; then
        print_error "$1 is not installed"
        return 1
    fi
    print_success "$1 is installed"
    return 0
}

# ============================================================================
# START
# ============================================================================

echo ""
echo "=================================================="
echo "  AutoParts Platform - Setup Script"
echo "=================================================="
echo ""

# ============================================================================
# 1. Check Prerequisites
# ============================================================================

print_info "Checking prerequisites..."
echo ""

PREREQS_OK=true

# Go
if check_command go; then
    GO_VERSION=$(go version | awk '{print $3}')
    print_info "Go version: $GO_VERSION"
else
    PREREQS_OK=false
fi

# Node.js
if check_command node; then
    NODE_VERSION=$(node --version)
    print_info "Node.js version: $NODE_VERSION"
else
    PREREQS_OK=false
fi

# npm
if check_command npm; then
    NPM_VERSION=$(npm --version)
    print_info "npm version: $NPM_VERSION"
else
    PREREQS_OK=false
fi

# Docker
if check_command docker; then
    DOCKER_VERSION=$(docker --version | awk '{print $3}')
    print_info "Docker version: $DOCKER_VERSION"
else
    PREREQS_OK=false
fi

# Docker Compose
if check_command docker-compose; then
    COMPOSE_VERSION=$(docker-compose --version | awk '{print $3}')
    print_info "Docker Compose version: $COMPOSE_VERSION"
else
    PREREQS_OK=false
fi

# Git
if check_command git; then
    GIT_VERSION=$(git --version | awk '{print $3}')
    print_info "Git version: $GIT_VERSION"
else
    PREREQS_OK=false
fi

echo ""

if [ "$PREREQS_OK" = false ]; then
    print_error "Some prerequisites are missing. Please install them and try again."
    exit 1
fi

print_success "All prerequisites are installed!"
echo ""

# ============================================================================
# 2. Project Structure
# ============================================================================

print_info "Creating project structure..."

# Create directories
mkdir -p backend/{cmd/{server,worker,migrate},internal/{domain,application,infrastructure,presentation},pkg,api/{openapi,graphql},migrations,config,scripts,tests}
mkdir -p backend/internal/domain/{product,order,user,inventory,cart}
mkdir -p backend/internal/application/{product,order,user,inventory,cart}
mkdir -p backend/internal/infrastructure/{postgres,redis,elasticsearch,http,queue}
mkdir -p backend/internal/presentation/{rest,graphql,middleware}
mkdir -p backend/pkg/{logger,validator,jwt,utils,errors}

mkdir -p frontend/src/{app,components,lib,store,types,styles}
mkdir -p frontend/src/components/{ui,layout,catalog,cart,order,admin,auth}
mkdir -p frontend/src/lib/{api,hooks,utils,validations}
mkdir -p frontend/public/{images,icons}

mkdir -p docs/{architecture,database,api,deployment,development}
mkdir -p infra/{docker,k8s,terraform}
mkdir -p scripts
mkdir -p logs

print_success "Project structure created!"
echo ""

# ============================================================================
# 3. Setup Backend
# ============================================================================

print_info "Setting up Backend..."

cd backend

# Initialize Go module (if not exists)
if [ ! -f "go.mod" ]; then
    print_info "Initializing Go module..."
    go mod init github.com/yourorg/autoparts-platform
    print_success "Go module initialized!"
fi

# Create .env.example
if [ ! -f ".env.example" ]; then
    cat > .env.example << 'EOF'
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
ENV=development

# Database
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=admin
DATABASE_PASSWORD=secure_password
DATABASE_NAME=autoparts
DATABASE_SSLMODE=disable
DATABASE_MAX_CONNECTIONS=25
DATABASE_MAX_IDLE_CONNECTIONS=5

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# ElasticSearch
ELASTICSEARCH_URL=http://localhost:9200
ELASTICSEARCH_USERNAME=
ELASTICSEARCH_PASSWORD=

# JWT
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_ACCESS_TOKEN_EXPIRE=15m
JWT_REFRESH_TOKEN_EXPIRE=7d

# Email (for notifications)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-email-password
SMTP_FROM=noreply@autoparts.com

# Payment Gateway
STRIPE_SECRET_KEY=sk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...

# File Storage
UPLOAD_DIR=./uploads
MAX_UPLOAD_SIZE=10485760

# Logging
LOG_LEVEL=debug
LOG_FORMAT=json

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000
EOF
    print_success ".env.example created!"
fi

# Copy .env.example to .env if not exists
if [ ! -f ".env" ]; then
    cp .env.example .env
    print_success ".env created from .env.example"
    print_warning "Please update .env with your configuration"
fi

# Create Makefile
if [ ! -f "Makefile" ]; then
    cat > Makefile << 'EOF'
.PHONY: help build run test lint migrate-up migrate-down migrate-create seed

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the server
	go build -o bin/server cmd/server/main.go

run: ## Run the server
	go run cmd/server/main.go

test: ## Run tests
	go test -v -race -cover ./...

test-coverage: ## Run tests with coverage
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Run linter
	golangci-lint run

migrate-up: ## Apply all migrations
	go run cmd/migrate/main.go up

migrate-down: ## Rollback last migration
	go run cmd/migrate/main.go down

migrate-create: ## Create new migration (usage: make migrate-create NAME=create_users_table)
	migrate create -ext sql -dir migrations -seq $(NAME)

seed: ## Load seed data
	go run scripts/seed.go

docker-build: ## Build Docker image
	docker build -t autoparts-backend:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 --env-file .env autoparts-backend:latest

clean: ## Clean build artifacts
	rm -rf bin/ coverage.out coverage.html
EOF
    print_success "Makefile created!"
fi

cd ..

print_success "Backend setup complete!"
echo ""

# ============================================================================
# 4. Setup Frontend
# ============================================================================

print_info "Setting up Frontend..."

cd frontend

# Create .env.example
if [ ! -f ".env.example" ]; then
    cat > .env.example << 'EOF'
# API
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_API_TIMEOUT=30000

# Environment
NEXT_PUBLIC_ENV=development

# Features
NEXT_PUBLIC_ENABLE_ANALYTICS=false
NEXT_PUBLIC_ENABLE_DEBUG=true

# Stripe (public key)
NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY=pk_test_...

# Google Analytics
NEXT_PUBLIC_GA_ID=G-XXXXXXXXXX
EOF
    print_success ".env.example created!"
fi

# Copy .env.example to .env.local if not exists
if [ ! -f ".env.local" ]; then
    cp .env.example .env.local
    print_success ".env.local created from .env.example"
    print_warning "Please update .env.local with your configuration"
fi

# Check if package.json exists
if [ ! -f "package.json" ]; then
    print_info "package.json not found. Please run 'npx create-next-app@latest' first"
fi

cd ..

print_success "Frontend setup complete!"
echo ""

# ============================================================================
# 5. Docker Compose Setup
# ============================================================================

print_info "Setting up Docker Compose..."

# Create docker-compose.yml
if [ ! -f "docker-compose.yml" ]; then
    cat > docker-compose.yml << 'EOF'
version: '3.9'

services:
  postgres:
    image: postgres:16-alpine
    container_name: autoparts-postgres
    environment:
      POSTGRES_DB: autoparts
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: secure_password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U admin -d autoparts"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - autoparts-network

  redis:
    image: redis:7-alpine
    container_name: autoparts-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5
    networks:
      - autoparts-network

  elasticsearch:
    image: elasticsearch:8.11.0
    container_name: autoparts-elasticsearch
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
      - "ES_JAVA_OPTS=-Xms512m -Xmx512m"
    ports:
      - "9200:9200"
      - "9300:9300"
    volumes:
      - elasticsearch_data:/usr/share/elasticsearch/data
    healthcheck:
      test: ["CMD-SHELL", "curl -f http://localhost:9200/_cluster/health || exit 1"]
      interval: 30s
      timeout: 10s
      retries: 5
    networks:
      - autoparts-network

volumes:
  postgres_data:
  redis_data:
  elasticsearch_data:

networks:
  autoparts-network:
    driver: bridge
EOF
    print_success "docker-compose.yml created!"
fi

print_success "Docker Compose setup complete!"
echo ""

# ============================================================================
# 6. Git Hooks
# ============================================================================

print_info "Setting up Git hooks..."

# Create pre-commit hook
mkdir -p .git/hooks

cat > .git/hooks/pre-commit << 'EOF'
#!/bin/bash

echo "Running pre-commit checks..."

# Backend
if [ -d "backend" ]; then
    cd backend
    echo "Checking Go code..."
    if ! gofmt -l . | read; then
        echo "✓ Go code is properly formatted"
    else
        echo "✗ Go code needs formatting. Run 'gofmt -w .'"
        exit 1
    fi
    cd ..
fi

# Frontend
if [ -d "frontend" ]; then
    cd frontend
    echo "Checking TypeScript code..."
    npm run lint --silent
    if [ $? -eq 0 ]; then
        echo "✓ TypeScript code passes linting"
    else
        echo "✗ TypeScript code has linting errors"
        exit 1
    fi
    cd ..
fi

echo "✓ Pre-commit checks passed!"
EOF

chmod +x .git/hooks/pre-commit

print_success "Git hooks setup complete!"
echo ""

# ============================================================================
# 7. Start Services
# ============================================================================

print_info "Starting Docker services..."
echo ""

docker-compose up -d

echo ""
print_success "Docker services started!"
echo ""

# Wait for services to be healthy
print_info "Waiting for services to be healthy..."
sleep 10

# Check service health
print_info "Checking service health..."
docker-compose ps

echo ""

# ============================================================================
# FINISH
# ============================================================================

print_success "=================================================="
print_success "  Setup Complete!"
print_success "=================================================="
echo ""

print_info "Next steps:"
echo ""
echo "  1. Update .env files with your configuration:"
echo "     - backend/.env"
echo "     - frontend/.env.local"
echo ""
echo "  2. Apply database migrations:"
echo "     cd backend && make migrate-up"
echo ""
echo "  3. Load seed data (optional):"
echo "     cd backend && make seed"
echo ""
echo "  4. Start development servers:"
echo ""
echo "     Backend:"
echo "     cd backend && make run"
echo "     → http://localhost:8080"
echo ""
echo "     Frontend:"
echo "     cd frontend && npm run dev"
echo "     → http://localhost:3000"
echo ""
echo "  5. View logs:"
echo "     docker-compose logs -f"
echo ""

print_info "Services:"
echo "  - PostgreSQL:     localhost:5432"
echo "  - Redis:          localhost:6379"
echo "  - ElasticSearch:  localhost:9200"
echo ""

print_info "Documentation:"
echo "  - Architecture:  docs/architecture/"
echo "  - API:           docs/api/"
echo "  - Database:      docs/database/"
echo ""

print_success "Happy coding! 🚀"
echo ""