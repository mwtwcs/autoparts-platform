# 🤝 Contributing to AutoParts Platform

Спасибо за интерес к улучшению проекта! Этот документ содержит руководство по разработке.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Git Workflow](#git-workflow)
- [Code Style](#code-style)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)

## 📜 Code of Conduct

- Будьте уважительны к другим участникам
- Конструктивная критика приветствуется
- Не допускается токсичное поведение

## 🚀 Getting Started

### Предварительные требования

- **Go** 1.22 или выше
- **Node.js** 20 или выше
- **Docker** и **Docker Compose**
- **Git**
- **PostgreSQL** 16 (опционально, можно через Docker)
- **Redis** 7 (опционально, можно через Docker)
- **ElasticSearch** 8 (опционально, можно через Docker)

### Установка окружения

1. **Fork и клонирование**

```bash
# Fork репозиторий через GitHub UI
# Затем клонируйте свой fork
git clone https://github.com/YOUR_USERNAME/autoparts-platform.git
cd autoparts-platform

# Добавьте upstream remote
git remote add upstream https://github.com/ORIGINAL_OWNER/autoparts-platform.git
```

2. **Установка зависимостей**

**Backend:**
```bash
cd backend
go mod download
```

**Frontend:**
```bash
cd frontend
npm install
```

3. **Настройка переменных окружения**

```bash
# Backend
cd backend
cp .env.example .env
# Отредактируйте .env

# Frontend
cd ../frontend
cp .env.example .env
# Отредактируйте .env
```

4. **Запуск через Docker Compose**

```bash
# В корне проекта
docker-compose up -d
```

5. **Применение миграций**

```bash
cd backend
make migrate-up
```

6. **Загрузка seed данных**

```bash
make seed
```

## 🔄 Development Workflow

### Локальная разработка

**Backend:**
```bash
cd backend
go run cmd/server/main.go
```

**Frontend:**
```bash
cd frontend
npm run dev
```

### Hot Reload

- **Backend**: Используйте [Air](https://github.com/cosmtrek/air)
  ```bash
  cd backend
  air
  ```

- **Frontend**: Next.js имеет встроенный hot reload
  ```bash
  npm run dev
  ```

## 🌿 Git Workflow

Мы используем **Git Flow**:

```
main (production)
├── develop (staging)
    ├── feature/your-feature-name
    ├── bugfix/issue-number-description
    └── hotfix/critical-fix
```

### Создание новой фичи

```bash
# Обновите develop
git checkout develop
git pull upstream develop

# Создайте feature branch
git checkout -b feature/add-product-search

# Работайте над фичей
# ... делайте коммиты ...

# Когда готово, push в свой fork
git push origin feature/add-product-search

# Откройте Pull Request на GitHub: feature/add-product-search → develop
```

### Именование веток

- `feature/` - новые фичи: `feature/add-user-profile`
- `bugfix/` - исправления багов: `bugfix/123-fix-cart-calculation`
- `hotfix/` - критические исправления: `hotfix/security-vulnerability`
- `refactor/` - рефакторинг: `refactor/improve-database-queries`
- `docs/` - документация: `docs/update-api-documentation`

### Commit Messages

Используйте **Conventional Commits**:

```
type(scope): subject

body (optional)

footer (optional)
```

**Типы:**
- `feat`: новая фича
- `fix`: исправление бага
- `docs`: документация
- `style`: форматирование кода
- `refactor`: рефакторинг
- `test`: добавление тестов
- `chore`: рутинные задачи

**Примеры:**

```bash
feat(catalog): add product search by VIN

Implemented VIN-based product search with support for
multiple vehicle makes and models.

Closes #123
```

```bash
fix(cart): correct total price calculation

Fixed bug where discounts were not properly applied
to the cart total.

Fixes #456
```

```bash
docs(api): update authentication endpoints

Added examples for JWT refresh token flow.
```

## 🎨 Code Style

### Backend (Go)

**Форматирование:**
```bash
# Автоформатирование
gofmt -w .
goimports -w .

# Линтинг
golangci-lint run
```

**Правила:**
- Используйте `gofmt` для форматирования
- Комментируйте экспортируемые функции и типы
- Длина строки: 120 символов
- Используйте осмысленные имена переменных
- Избегайте `panic` в production коде
- Обрабатывайте все ошибки

**Пример:**

```go
// CreateProduct создаёт новый продукт в каталоге.
// Возвращает ошибку, если продукт с таким SKU уже существует.
func (s *ProductService) CreateProduct(ctx context.Context, req CreateProductRequest) (*Product, error) {
    // Validate input
    if err := req.Validate(); err != nil {
        return nil, fmt.Errorf("invalid request: %w", err)
    }
    
    // Check if SKU exists
    exists, err := s.repo.ExistsBySKU(ctx, req.SKU)
    if err != nil {
        return nil, fmt.Errorf("failed to check SKU: %w", err)
    }
    if exists {
        return nil, ErrProductAlreadyExists
    }
    
    // Create product
    product := &Product{
        ID:    uuid.New(),
        SKU:   req.SKU,
        Name:  req.Name,
        Price: req.Price,
    }
    
    if err := s.repo.Save(ctx, product); err != nil {
        return nil, fmt.Errorf("failed to save product: %w", err)
    }
    
    return product, nil
}
```

### Frontend (TypeScript/React)

**Форматирование:**
```bash
# Автоформатирование
npm run format

# Линтинг
npm run lint
```

**Правила:**
- Используйте TypeScript для всего кода
- Функциональные компоненты + Hooks
- Именование: PascalCase для компонентов, camelCase для функций
- Длина строки: 100 символов
- Используйте `const` вместо `let` где возможно
- Деструктуризация props

**Пример:**

```typescript
interface ProductCardProps {
  product: Product;
  onAddToCart: (productId: string) => void;
}

export function ProductCard({ product, onAddToCart }: ProductCardProps) {
  const [isLoading, setIsLoading] = useState(false);
  
  const handleAddToCart = async () => {
    setIsLoading(true);
    try {
      await onAddToCart(product.id);
    } finally {
      setIsLoading(false);
    }
  };
  
  return (
    <div className="rounded-lg border p-4">
      <h3 className="text-lg font-semibold">{product.name}</h3>
      <p className="text-sm text-gray-600">{product.sku}</p>
      <p className="text-xl font-bold">${product.price}</p>
      
      <button
        onClick={handleAddToCart}
        disabled={isLoading}
        className="mt-4 w-full rounded bg-blue-600 px-4 py-2 text-white"
      >
        {isLoading ? 'Adding...' : 'Add to Cart'}
      </button>
    </div>
  );
}
```

### SQL

- Используйте UPPERCASE для ключевых слов SQL
- Форматируйте запросы для читаемости
- Используйте параметризованные запросы (защита от SQL injection)

```sql
SELECT 
    p.id,
    p.sku,
    p.name,
    p.price,
    b.name AS brand_name
FROM products p
INNER JOIN brands b ON p.brand_id = b.id
WHERE p.is_active = TRUE
  AND p.price BETWEEN $1 AND $2
ORDER BY p.created_at DESC
LIMIT $3 OFFSET $4;
```

## 🧪 Testing

### Backend Tests

```bash
cd backend

# Запуск всех тестов
go test ./...

# С покрытием
go test -cover ./...

# Генерация HTML отчёта
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Интеграционные тесты
go test -tags=integration ./...
```

**Структура тестов:**

```go
func TestProductService_CreateProduct(t *testing.T) {
    tests := []struct {
        name    string
        input   CreateProductRequest
        want    *Product
        wantErr bool
    }{
        {
            name: "valid product",
            input: CreateProductRequest{
                SKU:   "BRK-001",
                Name:  "Brake Pad",
                Price: 29.99,
            },
            want: &Product{
                SKU:   "BRK-001",
                Name:  "Brake Pad",
                Price: 29.99,
            },
            wantErr: false,
        },
        {
            name: "duplicate SKU",
            input: CreateProductRequest{
                SKU:   "EXISTING-SKU",
                Name:  "Product",
                Price: 10.00,
            },
            want:    nil,
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // ... test implementation
        })
    }
}
```

### Frontend Tests

```bash
cd frontend

# Unit tests
npm run test

# E2E tests
npm run test:e2e

# Coverage
npm run test:coverage
```

### Минимальные требования

- **Backend**: Покрытие тестами ≥ 70%
- **Frontend**: Покрытие тестами ≥ 60%
- Все новые фичи должны иметь тесты

## 🔍 Pull Request Process

1. **Убедитесь, что ваш код:**
   - Проходит все тесты
   - Соответствует code style
   - Имеет адекватное покрытие тестами
   - Документирован (если необходимо)

2. **Запустите проверки:**

```bash
# Backend
cd backend
make lint
make test

# Frontend
cd frontend
npm run lint
npm run test
```

3. **Создайте Pull Request:**
   - Заголовок: краткое описание изменений
   - Описание: подробное объяснение что и зачем
   - Ссылка на Issue (если есть)
   - Скриншоты (для UI изменений)

4. **Шаблон PR:**

```markdown
## Description
Brief description of what this PR does.

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Related Issues
Closes #123
Related to #456

## Testing
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manual testing completed

## Screenshots (if applicable)
[Add screenshots here]

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex code
- [ ] Documentation updated
- [ ] No new warnings generated
- [ ] Tests added
- [ ] All tests pass
```

5. **Code Review:**
   - Дождитесь review от maintainers
   - Внесите необходимые изменения
   - После approval, ваш PR будет merged

## 📝 Documentation

- Обновляйте README.md при изменении setup процесса
- Добавляйте комментарии к сложной логике
- Документируйте API изменения в `docs/api/`
- Создавайте диаграммы для сложных систем

## 🐛 Reporting Bugs

Используйте GitHub Issues:

1. Проверьте, что баг не был уже reported
2. Используйте шаблон Bug Report
3. Предоставьте:
   - Шаги для воспроизведения
   - Ожидаемое поведение
   - Актуальное поведение
   - Скриншоты
   - Версии (Go, Node.js, браузер)

## 💡 Feature Requests

1. Используйте GitHub Issues
2. Шаблон Feature Request
3. Объясните:
   - Проблему, которую решает фича
   - Предложенное решение
   - Альтернативы

## ❓ Questions

- Slack: #autoparts-dev
- Email: dev@autoparts.com
- GitHub Discussions

## 🙏 Thank You!

Спасибо за вклад в проект! 🎉