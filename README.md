# 🚗 AutoParts Platform - Enterprise E-Commerce для автозапчастей

## 📋 Описание проекта

Полнофункциональная e-commerce платформа для продажи автозапчастей с возможностью поиска по VIN, управления складами, мультиязычностью и аналитикой.

## 🏗️ Архитектура

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        FRONTEND LAYER                        │
│  Next.js 14 + React Server Components + TailwindCSS         │
└─────────────────────────────────────────────────────────────┘
                              ↓ HTTPS
┌─────────────────────────────────────────────────────────────┐
│                      API GATEWAY LAYER                       │
│              REST API + GraphQL + WebSocket                  │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                     APPLICATION LAYER (Go)                   │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │
│  │   Catalog    │ │    Order     │ │     User     │        │
│  │   Service    │ │   Service    │ │   Service    │        │
│  └──────────────┘ └──────────────┘ └──────────────┘        │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │
│  │  Inventory   │ │   Search     │ │  Analytics   │        │
│  │   Service    │ │   Service    │ │   Service    │        │
│  └──────────────┘ └──────────────┘ └──────────────┘        │
└─────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────┐
│                      DATA LAYER                              │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │
│  │  PostgreSQL  │ │    Redis     │ │ ElasticSearch│        │
│  │   (Primary)  │ │   (Cache)    │ │   (Search)   │        │
│  └──────────────┘ └──────────────┘ └──────────────┘        │
└─────────────────────────────────────────────────────────────┘
```

### Clean Architecture Layers

```
┌─────────────────────────────────────────┐
│         Presentation Layer              │
│    (HTTP Handlers, GraphQL, gRPC)       │
└─────────────────────────────────────────┘
                   ↓
┌─────────────────────────────────────────┐
│         Application Layer                │
│          (Use Cases / Business Logic)    │
└─────────────────────────────────────────┘
                   ↓
┌─────────────────────────────────────────┐
│            Domain Layer                  │
│  (Entities, Value Objects, Aggregates)   │
└─────────────────────────────────────────┘
                   ↓
┌─────────────────────────────────────────┐
│        Infrastructure Layer              │
│  (Database, Cache, External Services)    │
└─────────────────────────────────────────┘
```

## 🛠️ Технологический стек

### Backend
- **Language**: Go 1.22+
- **Web Framework**: Gin
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Search**: ElasticSearch 8
- **Migrations**: golang-migrate
- **Logging**: Zerolog
- **Auth**: JWT (golang-jwt)
- **Validation**: go-playground/validator
- **GraphQL**: gqlgen
- **ORM**: sqlx + pgx

### Frontend
- **Framework**: Next.js 14 (App Router)
- **Language**: TypeScript 5
- **Styling**: TailwindCSS 3
- **UI Components**: shadcn/ui
- **State Management**: Zustand
- **Data Fetching**: TanStack Query (React Query)
- **Forms**: React Hook Form + Zod
- **HTTP Client**: Axios
- **Internationalization**: next-intl

### DevOps
- **Containerization**: Docker + Docker Compose
- **CI/CD**: GitHub Actions
- **Code Quality**: golangci-lint, ESLint, Prettier
- **Testing**: Go testing, Jest, Playwright
- **Monitoring**: Prometheus + Grafana
- **Logging**: ELK Stack

## 📁 Структура проекта

```
autoparts-platform/
├── backend/                    # Go Backend
│   ├── cmd/                   # Entry points
│   │   ├── server/           # Main API server
│   │   ├── worker/           # Background workers
│   │   └── migrate/          # Migration tool
│   ├── internal/             # Private application code
│   │   ├── domain/           # Domain layer (DDD)
│   │   │   ├── product/
│   │   │   ├── order/
│   │   │   ├── user/
│   │   │   └── inventory/
│   │   ├── application/      # Application layer (Use Cases)
│   │   │   ├── product/
│   │   │   ├── order/
│   │   │   └── user/
│   │   ├── infrastructure/   # Infrastructure layer
│   │   │   ├── postgres/
│   │   │   ├── redis/
│   │   │   ├── elasticsearch/
│   │   │   └── http/
│   │   └── presentation/     # Presentation layer
│   │       ├── rest/
│   │       ├── graphql/
│   │       └── middleware/
│   ├── pkg/                  # Public libraries
│   │   ├── logger/
│   │   ├── validator/
│   │   ├── jwt/
│   │   └── utils/
│   ├── api/                  # API specifications
│   │   ├── openapi/
│   │   └── graphql/
│   ├── migrations/           # Database migrations
│   ├── config/              # Configuration files
│   ├── scripts/             # Utility scripts
│   ├── tests/               # Integration tests
│   ├── go.mod
│   ├── go.sum
│   ├── Dockerfile
│   └── .env.example
│
├── frontend/                 # Next.js Frontend
│   ├── src/
│   │   ├── app/             # App Router
│   │   │   ├── (auth)/      # Auth routes group
│   │   │   ├── (shop)/      # Shop routes group
│   │   │   ├── admin/       # Admin panel
│   │   │   ├── api/         # API routes
│   │   │   └── layout.tsx
│   │   ├── components/      # React components
│   │   │   ├── ui/          # shadcn/ui components
│   │   │   ├── layout/
│   │   │   ├── catalog/
│   │   │   ├── cart/
│   │   │   └── admin/
│   │   ├── lib/             # Libraries
│   │   │   ├── api/         # API client
│   │   │   ├── hooks/       # Custom hooks
│   │   │   ├── utils/       # Utilities
│   │   │   └── validations/ # Zod schemas
│   │   ├── store/           # Zustand stores
│   │   ├── types/           # TypeScript types
│   │   └── styles/          # Global styles
│   ├── public/
│   ├── package.json
│   ├── tsconfig.json
│   ├── tailwind.config.ts
│   ├── next.config.js
│   ├── Dockerfile
│   └── .env.example
│
├── docs/                     # Documentation
│   ├── architecture/
│   │   ├── c4-diagrams.md
│   │   ├── domain-model.md
│   │   └── api-design.md
│   ├── database/
│   │   ├── erd.md
│   │   └── schema.sql
│   ├── deployment/
│   └── development/
│
├── infra/                    # Infrastructure
│   ├── docker/
│   │   └── docker-compose.yml
│   ├── k8s/                 # Kubernetes manifests
│   └── terraform/           # Infrastructure as Code
│
├── scripts/                  # Utility scripts
│   ├── setup.sh
│   ├── seed-data.sh
│   └── deploy.sh
│
├── .github/                  # GitHub Actions
│   └── workflows/
│       ├── backend-ci.yml
│       ├── frontend-ci.yml
│       └── deploy.yml
│
├── .gitignore
├── README.md
├── CONTRIBUTING.md
└── LICENSE
```

## 🚀 Быстрый старт

### Предварительные требования

- Go 1.22+
- Node.js 20+
- Docker & Docker Compose
- PostgreSQL 16 (или через Docker)
- Redis 7 (или через Docker)
- ElasticSearch 8 (или через Docker)

### Установка

1. **Клонировать репозиторий**
```bash
git clone https://github.com/yourorg/autoparts-platform.git
cd autoparts-platform
```

2. **Настроить переменные окружения**
```bash
# Backend
cd backend
cp .env.example .env
# Отредактировать .env

# Frontend
cd ../frontend
cp .env.example .env
# Отредактировать .env
```

3. **Запустить через Docker Compose**
```bash
docker-compose up -d
```

4. **Применить миграции**
```bash
cd backend
make migrate-up
```

5. **Загрузить тестовые данные**
```bash
make seed
```

6. **Открыть приложение**
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- API Docs: http://localhost:8080/swagger

### Локальная разработка (без Docker)

**Backend:**
```bash
cd backend
go mod download
go run cmd/server/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

## 📚 Документация

- [Архитектура](docs/architecture/README.md)
- [API Documentation](docs/api/README.md)
- [Database Schema](docs/database/schema.md)
- [Deployment Guide](docs/deployment/README.md)
- [Contributing Guide](CONTRIBUTING.md)

## 🧪 Тестирование

**Backend тесты:**
```bash
cd backend
make test
make test-coverage
```

**Frontend тесты:**
```bash
cd frontend
npm run test
npm run test:e2e
```

## 📦 Deployment

### Production Build

**Backend:**
```bash
cd backend
docker build -t autoparts-backend:latest .
```

**Frontend:**
```bash
cd frontend
docker build -t autoparts-frontend:latest .
```

### CI/CD

Проект использует GitHub Actions для автоматического тестирования и деплоя.

## 🔐 Безопасность

- JWT авторизация
- RBAC (Role-Based Access Control)
- Rate limiting
- CORS настройка
- SQL injection protection
- XSS protection
- HTTPS only в production

## 📊 Мониторинг

- Health checks: `/health`
- Metrics: `/metrics` (Prometheus)
- Logs: structured JSON logging (Zerolog)

## 🤝 Вклад в проект

Читайте [CONTRIBUTING.md](CONTRIBUTING.md) для получения информации о процессе разработки.

## 📄 Лицензия

MIT License - см. [LICENSE](LICENSE)

## 👥 Команда

- **Technical Lead**: [Your Name]
- **Backend**: [Names]
- **Frontend**: [Names]
- **DevOps**: [Names]

## 📧 Контакты

- Email: support@autoparts.com
- Slack: #autoparts-dev
- Issues: [GitHub Issues](https://github.com/yourorg/autoparts-platform/issues)