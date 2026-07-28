GREEN := $(shell printf '\033[0;32m')
RED := $(shell printf '\033[0;31m')
NC := $(shell printf '\033[0m')
COVER_EXCLUDE := /cmd/|/internal/shared/s3

.PHONY: test test-coverpkg coverage up up-build down down-v logs ps

test: ## Запустить тесты (без integration)
	@echo "$(GREEN)Running tests...$(NC)"
	go test -v -race -count=1 -coverprofile=coverage.out $$(go list ./... | grep -vE '$(COVER_EXCLUDE)')
	@echo "$(GREEN)✅ Tests passed!$(NC)"

test-coverpkg: ## Тесты с тегом integration и -coverpkg
	@echo "$(GREEN)Running tests (integration + coverpkg)...$(NC)"
	@PKGS=$$(go list ./... | grep -vE '$(COVER_EXCLUDE)'); \
	COVERPKG=$$(echo "$$PKGS" | tr '\n' ',' | sed 's/,$$//'); \
	go test -v -race -count=1 -tags=integration -coverpkg="$$COVERPKG" -coverprofile=coverage.out $$PKGS
	@echo "$(GREEN)✅ Tests passed!$(NC)"

coverage-percent: ## Показать общий процент покрытия
	@if [ ! -f coverage.out ]; then \
		echo "$(RED)❌ coverage.out не найден. Запустите: make test или make test-integration$(NC)"; \
		exit 1; \
	fi
	@echo "$(GREEN)Покрытие кода:$(NC)"
	@go tool cover -func=coverage.out | grep total | awk '{printf "  Всего: $(GREEN)%s$(NC)\n", $$3}'

up: ## Поднять все контейнеры
	@echo "$(GREEN)Starting containers...$(NC)"
	docker compose up -d
	@echo "$(GREEN)✅ Up. Jaeger: http://localhost:16686 | Grafana: http://localhost:3000 | RabbitMQ: http://localhost:15672$(NC)"

up-build: ## Пересобрать образы и поднять контейнеры
	@echo "$(GREEN)Rebuilding and starting containers...$(NC)"
	docker compose up -d --build
	@echo "$(GREEN)✅ Up$(NC)"

down: ## Остановить контейнеры
	@echo "$(GREEN)Stopping containers...$(NC)"
	docker compose down

down-v: ## Остановить контейнеры и удалить volumes
	@echo "$(RED)Stopping containers and removing volumes...$(NC)"
	docker compose down -v

logs: ## Логи всех сервисов (make logs s=server — конкретного)
	docker compose logs -f $(s)

ps: ## Статус контейнеров
	docker compose ps