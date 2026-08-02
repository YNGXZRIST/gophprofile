GREEN := $(shell printf '\033[0;32m')
RED := $(shell printf '\033[0;31m')
NC := $(shell printf '\033[0m')
COVER_EXCLUDE := /cmd/|/internal/shared/s3

CHART        ?= k8s/avatars
RELEASE      ?= avatars
NAMESPACE    ?= gophprofile
IMAGE_REPO   ?= avatar-service
IMAGE_TAG    ?= 1.0.0
VALUES_DEV   ?= k8s/avatars/values-local.yaml
VALUES_PROD  ?= k8s/avatars/values-prod.yaml
HELM_TIMEOUT ?= 15m
CREATE_NS    ?= --create-namespace
HELM_ARGS    ?=

.PHONY: test test-coverpkg coverage up up-build down down-v logs ps \
	helm-repos helm-deps helm-lint helm-image \
	helm-dev helm-prod helm-template-dev helm-template-prod \
	helm-status helm-uninstall helm-check-env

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

helm-repos: ## Добавить helm-репозитории зависимостей чарта
	@echo "$(GREEN)Adding helm repos...$(NC)"
	helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
	helm repo add grafana-community https://grafana-community.github.io/helm-charts/
	helm repo add open-telemetry https://open-telemetry.github.io/opentelemetry-helm-charts
	helm repo add jaegertracing https://jaegertracing.github.io/helm-charts
	helm repo add hashicorp https://helm.releases.hashicorp.com
	helm repo add bitnami https://charts.bitnami.com/bitnami
	helm repo update

helm-deps: ## Скачать зависимости чарта в charts/
	@echo "$(GREEN)Building chart dependencies...$(NC)"
	helm dependency build $(CHART)

helm-lint: ## Проверить чарт (make helm-lint VALUES=...)
	helm lint $(CHART) -f $(VALUES_DEV)

helm-image: ## Собрать образ приложения для кластера
	@echo "$(GREEN)Building $(IMAGE_REPO):$(IMAGE_TAG)...$(NC)"
	docker build -t $(IMAGE_REPO):$(IMAGE_TAG) -f docker/Dockerfile .

helm-template-dev: ## Отрендерить манифесты dev без установки
	helm template $(RELEASE) $(CHART) -f $(VALUES_DEV) --set image.tag=$(IMAGE_TAG) $(HELM_ARGS)

helm-template-prod: ## Отрендерить манифесты prod без установки
	helm template $(RELEASE) $(CHART) -f $(VALUES_PROD) --set image.tag=$(IMAGE_TAG) $(HELM_ARGS)

helm-dev: helm-deps helm-image ## Развернуть в dev (локальный кластер, образ собирается локально)
	@echo "$(GREEN)Deploying $(RELEASE) to dev (ns: $(NAMESPACE))...$(NC)"
	helm upgrade --install $(RELEASE) $(CHART) \
		--namespace $(NAMESPACE) $(CREATE_NS) \
		-f $(VALUES_DEV) \
		--set image.repository=$(IMAGE_REPO) \
		--set image.tag=$(IMAGE_TAG) \
		--timeout $(HELM_TIMEOUT) --wait $(HELM_ARGS)
	@echo "$(GREEN)✅ Deployed. Grafana: kubectl port-forward svc/$(RELEASE)-grafana 3000:3000$(NC)"

helm-check-env: ## Проверить, что prod-секреты заданы в окружении
	@if [ -z "$$DATABASE_DSN" ]; then echo "$(RED)❌ не задана DATABASE_DSN$(NC)"; exit 1; fi
	@if [ -z "$$RABBITMQ_URL" ]; then echo "$(RED)❌ не задана RABBITMQ_URL$(NC)"; exit 1; fi
	@if [ -z "$$S3_ACCESS_KEY" ]; then echo "$(RED)❌ не задана S3_ACCESS_KEY$(NC)"; exit 1; fi
	@if [ -z "$$S3_SECRET_KEY" ]; then echo "$(RED)❌ не задана S3_SECRET_KEY$(NC)"; exit 1; fi

helm-prod: helm-check-env helm-deps ## Развернуть в prod (секреты из окружения, образ из реестра)
	@echo "$(GREEN)Deploying $(RELEASE) to prod (ns: $(NAMESPACE))...$(NC)"
	helm upgrade --install $(RELEASE) $(CHART) \
		--namespace $(NAMESPACE) $(CREATE_NS) \
		-f $(VALUES_PROD) \
		--set image.repository=$(IMAGE_REPO) \
		--set image.tag=$(IMAGE_TAG) \
		--set-string secrets.databaseUrl="$$DATABASE_DSN" \
		--set-string secrets.rabbitmqUrl="$$RABBITMQ_URL" \
		--set-string secrets.s3AccessKey="$$S3_ACCESS_KEY" \
		--set-string secrets.s3SecretKey="$$S3_SECRET_KEY" \
		--timeout $(HELM_TIMEOUT) --wait --atomic $(HELM_ARGS)
	@echo "$(GREEN)✅ Deployed$(NC)"

helm-status: ## Статус релиза и подов
	helm status $(RELEASE) --namespace $(NAMESPACE)
	kubectl get pods --namespace $(NAMESPACE)

helm-uninstall: ## Удалить релиз
	@echo "$(RED)Uninstalling $(RELEASE)...$(NC)"
	helm uninstall $(RELEASE) --namespace $(NAMESPACE)