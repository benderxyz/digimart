# Digimart

Маркетплейс цифровых товаров для разработчиков. Площадка, где авторы продают шаблоны, темы, сниппеты, UI-киты и другие цифровые товары.

## Возможности

- **Каталог товаров**: REST + gRPC API, фильтрация по категориям, Redis-кеш
- **Заказы**: создание заказов, идемпотентность платежей, статусная модель
- **Webhook-доставка**: асинхронная доставка с exponential backoff и дедупликацией
- **Event-driven**: pub/sub через event bus и Apache Kafka
- **Circuit Breaker**: защита от каскадных отказов при вызове внешних сервисов
- **Observability**: Prometheus-метрики, Grafana-дашборды, health checks, structured logging

## Стек технологий

- **Язык**: Go 1.26
- **База данных**: PostgreSQL 15
- **Кеш**: Redis 7
- **API**: REST + gRPC (Protocol Buffers)
- **Очереди**: Apache Kafka (Zookeeper)
- **Мониторинг**: Prometheus, Grafana
- **Инфраструктура**: Docker, Docker Compose, Kubernetes (HPA)
- **CI/CD**: GitLab CI/CD

## Архитектура

Проект построен по принципам Clean Architecture:

```
cmd/api/              - точка входа, инициализация зависимостей
internal/
  domain/             - доменные модели (Product, User, Order, Webhook)
  repository/         - работа с БД (PostgreSQL) + mock-реализации
  service/            - бизнес-логика, кеширование, валидация
  handler/            - HTTP и event handlers
  grpc/               - gRPC сервер (ProductService)
  middleware/         - CORS, logging, recovery, metrics
  event/              - event bus для pub/sub
  worker/             - worker pool для асинхронной обработки
  circuitbreaker/     - circuit breaker (closed/open/half-open)
  kafka/              - Kafka producer/consumer
  metrics/            - Prometheus метрики
  config/             - конфигурация из env
api/proto/            - Protocol Buffers определения + сгенерированный код
k8s/                  - Kubernetes манифесты (deployment, service, HPA)
monitoring/           - Grafana дашборды
migrations/           - SQL миграции
test/integration/     - интеграционные тесты
```

## Быстрый старт

### Требования

- Go 1.26+
- Docker & Docker Compose
- PostgreSQL 15+
- Redis 7+

### Запуск инфраструктуры

```bash
docker-compose up -d
```

Поднимет PostgreSQL, Redis, Zookeeper и Kafka.

### Запуск приложения

```bash
make run
# или
go run cmd/api/main.go
```

HTTP сервер: `http://localhost:8080`
gRPC сервер: `localhost:50051`

### Тесты

```bash
# Unit тесты
make test

# Интеграционные тесты (требуют запущенные PostgreSQL и Redis)
go test -tags=integration ./test/integration/...
```

### Docker

```bash
make docker-build
make docker-run
```

## Конфигурация

Все настройки через переменные окружения:

```bash
# Server
SERVER_PORT=8080
SERVER_READ_TIMEOUT=10s
SERVER_WRITE_TIMEOUT=15s
SERVER_SHUTDOWN_TIMEOUT=30s

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=digimart
DB_PASSWORD=digimart_secret
DB_NAME=digimart
DB_SSLMODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_MAX_LIFETIME=5m

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONNS=5

# App
APP_ENV=development
LOG_LEVEL=info
```

## API Endpoints

### Health Checks

```bash
GET /health/live    # Liveness probe (Kubernetes)
GET /health/ready   # Readiness probe (проверяет DB + Redis)
GET /metrics        # Prometheus метрики
```

### Products API (REST)

```bash
GET    /api/products?limit=20&offset=0&category=templates&min_price=10&max_price=100
POST   /api/products
GET    /api/products/{id}
PUT    /api/products/{id}
DELETE /api/products/{id}
```

### Orders API

```bash
POST /api/orders                    # Создать заказ
GET  /api/orders/{id}               # Получить заказ
POST /api/orders/{id}/confirm       # Подтвердить заказ
POST /api/orders/{id}/cancel        # Отменить заказ
GET  /api/users/{id}/orders         # Заказы пользователя
```

### Webhooks API

```bash
POST /api/webhooks/process/pending   # Обработка ожидающих webhook'ов
POST /api/webhooks/process/retry     # Retry неуспешных доставок
```

### gRPC API (порт 50051)

- `GetProduct` - получить товар по ID
- `ListProducts` - список товаров с фильтрацией и пагинацией
- `CreateProduct` - создать товар
- `UpdateProduct` - обновить товар
- `DeleteProduct` - удалить товар

Proto-файлы: `api/proto/product.proto`

## Kubernetes

```bash
kubectl apply -f k8s/
```

Включает:
- Deployment (3 реплики, resource limits, health probes)
- Service (ClusterIP)
- HPA (автоскейлинг по CPU 70% и Memory 80%, от 3 до 10 подов)

## Мониторинг

Grafana дашборд (`monitoring/grafana/dashboards/`) включает:
- HTTP request rate и duration (P95)
- Order creation rate и status distribution
- Webhook delivery success rate и attempts
- Database query performance
- Cache hit rate
- Circuit breaker state
- Active connections

## CI/CD

GitLab CI/CD pipeline (`.gitlab-ci.yml`):
1. **lint** - golangci-lint
2. **test** - unit тесты с coverage + интеграционные тесты
3. **build** - сборка бинарника
4. **docker** - сборка и push Docker образа
5. **deploy** - автоматический деплой на staging, ручной на production

## Ключевые паттерны

- **Clean Architecture** - разделение на domain, repository, service, handler
- **Event-Driven Architecture** - pub/sub через event bus и Kafka
- **Circuit Breaker** - защита от каскадных отказов (closed → open → half-open)
- **Exponential Backoff** - retry webhook'ов (1s, 2s, 4s... до 10min, макс 10 попыток)
- **Idempotency Keys** - защита от дублирования заказов
- **Worker Pool** - асинхронная обработка с ограниченной конкурентностью
- **Cache Invalidation** - инвалидация Redis кеша при обновлении данных
- **Multi-stage Docker Build** - оптимизированный образ

## Лицензия

MIT
