# Notification Service

Сервис отложенных уведомлений с поддержкой Redis и RabbitMQ.

## Возможности

- Создание отложенных уведомлений
- Отслеживание статуса уведомлений
- Отмена уведомлений
- Поддержка различных типов уведомлений (email, reminder, alert)
- Интеграция с Redis для кэширования
- Интеграция с RabbitMQ для очередей

## API Документация

### Swagger UI

После запуска приложения, документация API доступна по адресу:
```
http://localhost:8080/swagger/index.html
```

### Основные эндпоинты

- `POST /notify` - Создание нового уведомления
- `GET /notify/{id}` - Получение статуса уведомления
- `DELETE /notify/{id}` - Удаление уведомления
- `GET /health` - Проверка здоровья сервиса

## Установка и запуск

### Локальный запуск

1. Установите зависимости:
```bash
go mod tidy
```

2. Запустите приложение:
```bash
make run
```

### Docker Compose

1. Запустите все сервисы:
```bash
make docker-up
```

2. Запустите с дополнительными инструментами (Redis Commander):
```bash
make docker-up-tools
```

3. Остановите сервисы:
```bash
make docker-down
```

## Генерация Swagger документации

Для обновления Swagger документации после изменения API:

```bash
make swagger-generate
```

## Примеры использования

### Создание уведомления

```bash
curl -X POST http://localhost:8080/notify \
  -H "Content-Type: application/json" \
  -d '{
    "delayed_time": "2024-01-15T10:30:00Z",
    "content": "Напоминание о встрече",
    "type": "reminder"
  }'
```

### Получение статуса уведомления

```bash
curl http://localhost:8080/notify/notif_1705312200000000000
```

### Удаление уведомления

```bash
curl -X DELETE http://localhost:8080/notify/notif_1705312200000000000
```

## Конфигурация

Настройки приложения находятся в файле `config/config.yaml`:

```yaml
env: dev
storage: 
http_server:
  port: ":8080"
  timeout: 5s
  idle_timeout: 60s

redis:
  addr: "redis:6379"
  password: ""
  db: 0

rabbitmq:
  url: "amqp://guest:guest@rabbitmq:5672/"
  exchange: "notifications"
  queue: "notifications"
```

## Доступные команды

```bash
make help
```

Основные команды:
- `make run` - Запуск приложения локально
- `make build` - Сборка приложения
- `make swagger-generate` - Генерация Swagger документации
- `make docker-up` - Запуск через Docker Compose
- `make docker-down` - Остановка Docker Compose
- `make docker-logs` - Просмотр логов

## Архитектура

Проект использует Clean Architecture с разделением на слои:

- **Domain** - Бизнес-логика и сущности
- **Application** - Сервисы приложения и DTO
- **Infrastructure** - Реализация репозиториев и внешних сервисов
- **Presentation** - HTTP хендлеры и маршруты

## Технологии

- **Go** - Основной язык
- **Gin** - HTTP фреймворк
- **Redis** - Кэширование и хранение
- **RabbitMQ** - Очереди сообщений
- **Swagger** - API документация
- **Docker** - Контейнеризация
