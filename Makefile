.PHONY: run build docker-build docker-up docker-down docker-logs docker-clean help swagger-init swagger-generate

# Запуск приложения локально
run:
	go run cmd/api/main.go

# Сборка приложения
build:
	go build -o bin/notification cmd/api/main.go

# Инициализация Swagger
swagger-init:
	swag init -g cmd/api/main.go -o docs

# Генерация Swagger документации
swagger-generate:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

# Сборка Docker образа
docker-build:
	docker build -t notification-service .

# Запуск всех сервисов через Docker Compose
docker-up:
	docker-compose up -d

# Запуск с дополнительными инструментами (Redis Commander)
docker-up-tools:
	docker-compose --profile tools up -d

# Остановка всех сервисов
docker-down:
	docker-compose down

# Просмотр логов
docker-logs:
	docker-compose logs -f

# Просмотр логов конкретного сервиса
docker-logs-app:
	docker-compose logs -f app

# Очистка Docker ресурсов
docker-clean:
	docker-compose down -v --remove-orphans
	docker system prune -f

# Полная очистка (включая образы)
docker-clean-all:
	docker-compose down -v --remove-orphans
	docker system prune -af

# Проверка статуса сервисов
docker-status:
	docker-compose ps

# Перезапуск приложения
docker-restart:
	docker-compose restart app

# Справка
help:
	@echo "Доступные команды:"
	@echo "  run              - Запуск приложения локально"
	@echo "  build            - Сборка приложения"
	@echo "  swagger-init     - Инициализация Swagger"
	@echo "  swagger-generate - Генерация Swagger документации"
	@echo "  docker-build     - Сборка Docker образа"
	@echo "  docker-up        - Запуск всех сервисов"
	@echo "  docker-up-tools  - Запуск с дополнительными инструментами"
	@echo "  docker-down      - Остановка всех сервисов"
	@echo "  docker-logs      - Просмотр логов"
	@echo "  docker-logs-app  - Просмотр логов приложения"
	@echo "  docker-clean     - Очистка Docker ресурсов"
	@echo "  docker-clean-all - Полная очистка"
	@echo "  docker-status    - Статус сервисов"
	@echo "  docker-restart   - Перезапуск приложения"
	@echo "  help             - Показать эту справку"