# Subscription Service

REST API сервис для управления онлайн-подписками пользователей.

## 🚀 Технологии

- **Go 1.25** - язык программирования
- **Gin** - HTTP веб-фреймворк
- **PostgreSQL 15** - база данных
- **sqlx** - работа с SQL
- **Docker** - контейнеризация
- **Swagger** - документация API

## 🛠 Быстрый старт

### Предварительные требования

- Docker и Docker Compose
- Go 1.25+ (для локальной разработки)

### Запуск через Docker

```bash
# Клонировать репозиторий
git clone <your-repo-url>
cd subscription-service

# Запустить сервисы
docker-compose up --build

# Сервис доступен на http://localhost:8080
# Swagger UI: http://localhost:8080/swagger/index.html
```

### Локальный запуск

```bash
# Установить зависимости
go mod tidy

# Запустить PostgreSQL
docker run -d --name postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=subscriptions \
  -p 5432:5432 postgres:15-alpine

# Применить миграции
psql -h localhost -U postgres -d subscriptions -f migrations/001_init.sql

# Запустить приложение
go run cmd/main.go
```

## 📡 API Endpoints

### Подписки

| Метод | URL | Описание |
|-------|-----|----------|
| `POST` | `/subscriptions` | Создать подписку |
| `GET` | `/subscriptions` | Получить все подписки |
| `GET` | `/subscriptions/:id` | Получить подписку по ID |
| `PUT` | `/subscriptions/:id` | Обновить подписку |
| `DELETE` | `/subscriptions/:id` | Удалить подписку |
| `GET` | `/subscriptions/cost` | Подсчитать стоимость |

### Health Check

```bash
GET /health
```

## 📝 Примеры запросов

### Создание подписки

```bash
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Подсчет стоимости

```bash
# Базовая стоимость за период
curl "http://localhost:8080/subscriptions/cost?start_date=01-2025&end_date=12-2025"

# С фильтрацией
curl "http://localhost:8080/subscriptions/cost?start_date=01-2025&end_date=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Netflix"
```

## 📊 Структура данных

```json
{
  "id": "uuid",
  "service_name": "string",
  "price": "integer (рубли)",
  "user_id": "uuid",
  "start_date": "MM-YYYY",
  "end_date": "MM-YYYY (опционально)",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

## 🧪 Тестирование

```bash
# Запустить все тесты
go test ./... -v
```

## 🔧 Конфигурация

Настройки через `.env` файл:

```env
SERVER_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=subscriptions
DB_SSLMODE=disable
```

## 📖 Swagger документация

После запуска доступна по адресу:
```
http://localhost:8080/swagger/index.html
```