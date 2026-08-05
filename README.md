# GophProfile — микросервис управления аватарками

![Покрытие тестами](.badges/coverage.svg)

Микросервис для загрузки, хранения, асинхронной обработки и раздачи аватарок пользователей. Пользователь один раз загружает изображение, а сторонние платформы получают его в нужном размере по REST API. Сервис построен на Go, PostgreSQL, S3 (MinIO) и RabbitMQ.

## Описание

GophProfile принимает изображение, сохраняет оригинал в S3, метаданные — в PostgreSQL, и асинхронно (через RabbitMQ + worker) генерирует миниатюры `100x100` и `300x300`. Отдаёт как бинарные данные картинки, так и JSON-метаданные, а также предоставляет простой веб-интерфейс.

Ключевые свойства:

- **Асинхронная обработка** миниатюр и удаления файлов через брокер (worker-сервис).
- **Transactional Outbox** — запись в БД и постановка события в очередь происходят в одной транзакции, что гарантирует, что событие не потеряется и будет доставлено (at-least-once).
- **Идемпотентность** обработчиков и отдельные очереди DLX/DLQ для «отравленных» сообщений.
- **Health-check** БД, S3 и брокера.

## Технологический стек

| Компонент        | Технология                          |
| ---------------- | ----------------------------------- |
| Язык             | Go 1.26                             |
| HTTP-роутинг     | stdlib `net/http` (ServeMux, Go 1.22+ patterns) |
| База данных      | PostgreSQL 16                       |
| Хранилище файлов | S3-совместимое (MinIO)             |
| Брокер сообщений | RabbitMQ 3.13 (direct exchange + DLX/DLQ) |
| Контейнеризация  | Docker, Docker Compose             |
| Миграции         | `golang-migrate`                    |

## Структура проекта

```
/
├── cmd/
│   ├── server/                  # Точка входа HTTP-сервера
│   └── worker/                  # Точка входа воркера
├── internal/
│   ├── domain/                  # Доменные сущности и константы
│   ├── repository/              # Репозитории (avatars, outbox)
│   ├── server/
│   │   ├── app/                 # Сборка и запуск сервера
│   │   ├── config/              # Конфигурация сервера
│   │   ├── handler/
│   │   │   ├── api/v1/          # REST API (avatars, users)
│   │   │   ├── web/             # Веб-интерфейс (форма, галерея)
│   │   │   ├── ops/             # Служебные эндпоинты (health)
│   │   │   └── httpx/           # Общие HTTP-хелперы и константы
│   │   ├── middleware/          # Middleware (X-User-ID)
│   │   ├── route/               # Композиция маршрутов
│   │   └── service/             # Бизнес-логика
│   ├── worker/
│   │   ├── app/                 # Сборка и запуск воркера
│   │   ├── config/              # Конфигурация воркера
│   │   ├── consumer/            # Обработчики очередей (resize, delete)
│   │   └── publisher/           # Публикация событий из outbox
│   └── shared/                  # Общие пакеты
│       ├── broker/              # RabbitMQ-адаптер и события
│       ├── db/                  # Подключение, tx-менеджер, retry, ошибки
│       ├── s3/                  # S3-клиент
│       ├── env/                 # Хелперы чтения env
│       ├── deps/                # Контейнер зависимостей
│       ├── errors/              # Обёртки ошибок (labelerrors)
│       └── migrator/            # Применение миграций
├── migrations/                  # SQL-миграции
├── web/static/                  # Веб-интерфейс (index.html)
├── api/openapi.yaml             # Спецификация REST API (OpenAPI 3.0)
├── docs/ARCHITECTURE.md         # Схемы архитектуры, включая K8s
├── k8s/avatars/                 # Helm-чарт (шаблоны, values, конфиги сабчартов)
├── docker/Dockerfile            # Multi-stage сборка server + worker
├── docker-compose.yml           # Локальное окружение
└── Makefile                     # Тесты, покрытие, compose, деплой в K8s
```

## Документация

| Документ | Что внутри |
| -------- | ---------- |
| [`api/openapi.yaml`](api/openapi.yaml) | Спецификация REST API: маршруты, схемы запросов и ответов, коды ошибок |
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | Диаграммы потока данных, Transactional Outbox, топология Kubernetes, наблюдаемость, безопасность |

Открыть спецификацию в Swagger UI:

```bash
docker run --rm -p 8081:8080 \
  -e SWAGGER_JSON=/spec/openapi.yaml \
  -v "$PWD/api:/spec" swaggerapi/swagger-ui
```

## Быстрый старт

Всё окружение (PostgreSQL, RabbitMQ, MinIO, миграции, сервер и воркер) поднимается одной командой:

```bash
docker-compose up --build
```

После старта доступны:

- Сервис / веб-интерфейс — `http://localhost:8080`
- Health-check — `http://localhost:8080/health`
- RabbitMQ Management — `http://localhost:15672` (guest/guest)
- MinIO Console — `http://localhost:9001` (minioadmin/minioadmin)

Те же операции через Makefile:

```bash
make up          # поднять всё окружение
make up-build    # пересобрать образы и поднять
make logs s=server
make ps
make down        # остановить
make down-v      # остановить и удалить volumes
```

### Локальный запуск без Docker

```bash
go mod tidy
go run ./cmd/server   # HTTP-сервер
go run ./cmd/worker   # Воркер обработки изображений
```

## Деплой в Kubernetes

Helm-чарт лежит в `k8s/avatars`. Кроме самого приложения он подтягивает восемь сабчартов: PostgreSQL, RabbitMQ, MinIO, OpenTelemetry Collector, Jaeger, Loki, Prometheus и Grafana.

### Подготовка

```bash
make helm-repos   # добавить helm-репозитории зависимостей (один раз)
make helm-deps    # скачать зависимости в k8s/avatars/charts/
```

### Dev — локальный кластер

```bash
make helm-dev NAMESPACE=gophprofile
```

Цель сама собирает образ `avatar-service:1.0.0` и ставит релиз с `k8s/avatars/values-local.yaml`. Реестра нет, поэтому образ должен быть виден кластеру — для Rancher Desktop с движком `containerd` собирать надо через `nerdctl --namespace k8s.io build`.

Проверить и открыть:

```bash
make helm-status NAMESPACE=gophprofile

kubectl port-forward -n gophprofile svc/avatars-goph-profile 8080:80   # приложение
kubectl port-forward -n gophprofile svc/avatars-grafana 3000:3000      # Grafana

kubectl get secret -n gophprofile avatars-grafana-admin \
  -o jsonpath='{.data.GF_SECURITY_ADMIN_PASSWORD}' | base64 -d
```

### Prod

Секреты не хранятся в репозитории — они передаются из окружения, а цель падает заранее, если хоть один не задан:

```bash
export DATABASE_DSN='postgres://user:pass@pg:5432/avatars?sslmode=require'
export RABBITMQ_URL='amqp://user:pass@rabbit:5672/'
export S3_ACCESS_KEY='...'
export S3_SECRET_KEY='...'

make helm-prod \
  NAMESPACE=production \
  IMAGE_REPO=registry.example.com/avatars \
  IMAGE_TAG=1.2.3
```

Используется `k8s/avatars/values-prod.yaml`, деплой идёт с `--atomic` — при неудаче Helm откатывается сам.

### Полезное

```bash
make helm-template-dev              # отрендерить манифесты без установки
make helm-lint
make helm-uninstall NAMESPACE=gophprofile
```

Переопределяются переменные `CHART`, `RELEASE`, `NAMESPACE`, `IMAGE_REPO`, `IMAGE_TAG`, `VALUES_DEV`, `VALUES_PROD`, `HELM_TIMEOUT`, `CREATE_NS`, `HELM_ARGS`. Произвольные флаги helm:

```bash
make helm-dev HELM_ARGS='--set rbac.create=true --set jaeger.enabled=false'
```

Имя релиза менять не стоит: на `avatars` завязаны адреса сервисов в `values-local.yaml` и подстановки в конфигах Prometheus, OTel и Grafana.

### Безопасность подов

Чарт задаёт `runAsNonRoot` с uid 10001, `readOnlyRootFilesystem`, `capabilities.drop: [ALL]` и `seccompProfile: RuntimeDefault`; ServiceAccount создаётся без монтирования токена. Метки Pod Security Admission вешаются на namespace:

```bash
kubectl label namespace gophprofile \
  pod-security.kubernetes.io/enforce=baseline \
  pod-security.kubernetes.io/audit=restricted \
  pod-security.kubernetes.io/warn=restricted \
  pod-security.kubernetes.io/enforce-version=latest --overwrite
```

Либо namespace создаёт сам чарт вместе с метками:

```bash
make helm-dev CREATE_NS= NAMESPACE=gophprofile HELM_ARGS='--set namespace.create=true'
```

Подробнее — в [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Конфигурация

Приложение настраивается через переменные окружения:

| Переменная       | Назначение                               | Пример                                                        |
| ---------------- | ---------------------------------------- | ------------------------------------------------------------- |
| `SERVER_ADDR`    | Адрес HTTP-сервера                       | `:8080`                                                       |
| `METRICS_ADDR`   | Адрес эндпоинта `/metrics` для Prometheus | `:9100`                                                      |
| `DATABASE_DSN`   | Строка подключения к PostgreSQL          | `postgres://avatars:avatars@postgres:5432/avatars?sslmode=disable` |
| `RABBITMQ_URL`   | Строка подключения к RabbitMQ            | `amqp://guest:guest@rabbitmq:5672/`                           |
| `S3_ENDPOINT`    | Адрес S3/MinIO                           | `minio:9000`                                                 |
| `S3_ACCESS_KEY`  | Ключ доступа S3                          | `minioadmin`                                                 |
| `S3_SECRET_KEY`  | Секретный ключ S3                        | `minioadmin`                                                 |
| `S3_BUCKET`      | Бакет для аватарок                       | `avatars`                                                    |
| `S3_REGION`      | Регион S3                                | `us-east-1`                                                  |
| `S3_USE_SSL`     | Использовать TLS для S3                  | `false`                                                      |

## API

Полная спецификация — [`api/openapi.yaml`](api/openapi.yaml). Ниже краткая сводка.

Заголовок `X-User-ID: string` обязателен для загрузки и удаления. Операции чтения — публичные.

| Метод и путь                              | Описание                                            | Заголовки    |
| ----------------------------------------- | --------------------------------------------------- | ------------ |
| `POST /api/v1/avatars`                    | Загрузка аватарки (`multipart/form-data`, до 10 МБ) | `X-User-ID`  |
| `GET /api/v1/avatars/{id}`                | Бинарные данные картинки                            | —            |
| `GET /api/v1/avatars/{id}/metadata`       | JSON-метаданные аватарки                            | —            |
| `DELETE /api/v1/avatars/{id}`             | Удаление аватарки                                   | `X-User-ID`  |
| `GET /api/v1/users/{id}/avatar`           | Текущая аватарка пользователя                       | —            |
| `DELETE /api/v1/users/{id}/avatar`        | Удаление аватарки пользователя                      | `X-User-ID`  |
| `GET /api/v1/users/{id}/avatars`          | Список аватарок пользователя                        | —            |
| `GET /health`                             | Статус БД, S3 и брокера                             | —            |
| `GET /web/upload`, `POST /web/upload`     | Веб-форма загрузки                                  | —            |
| `GET /web/gallery/{id}`                   | Галерея аватарок пользователя                       | —            |

### Получение изображения

```
GET /api/v1/avatars/{id}?size=300x300
```

- `size` (optional): `original` (по умолчанию), `100x100`, `300x300`. Если миниатюра ещё не готова — возвращается оригинал.
- Ответ `200`: бинарные данные с заголовками `Content-Type: image/jpeg|png|webp`, `Cache-Control: max-age=86400`, `ETag`. Поддерживается условный запрос `If-None-Match` → `304 Not Modified`.
- Ответ `404`: `{"error": "Avatar not found"}`.

### Загрузка

```
POST /api/v1/avatars
X-User-ID: user-123
Content-Type: multipart/form-data;  file=<binary>
```

Ответ `201`:

```json
{
  "id": "uuid",
  "user_id": "user-123",
  "url": "/api/v1/avatars/uuid",
  "status": "processing",
  "created_at": "2026-01-01T00:00:00Z"
}
```

Коды ошибок: `400` (нет `X-User-ID` / неверный запрос), `413` (файл больше 10 МБ), `403` (удаление чужой аватарки).

## Архитектура

### Компоненты

| Компонент | Роль |
|---|---|
| **server** | HTTP API и веб-интерфейс: приём загрузок, отдача изображений и метаданных |
| **worker** | Генерация миниатюр, удаление файлов, публикация outbox-событий |
| **PostgreSQL** | Метаданные аватарок, таблица outbox, ключи идемпотентности |
| **S3 / MinIO** | Оригиналы изображений и миниатюры |
| **RabbitMQ** | Очереди задач с DLX/DLQ |
| **OTel Collector** | Приём телеметрии по OTLP и раздача в Jaeger, Loki, Prometheus |

Server и worker собираются из одного образа и различаются командой запуска: `/app/server` и `/app/worker`.

### Обработка загрузки

```
                    ┌──────────┐   tx    ┌────────────┐
      POST /avatars │  server  │────────▶│ PostgreSQL │ (avatars + outbox)
    ───────────────▶│          │         └────────────┘
                    └────┬─────┘
                         │ upload оригинала
                         ▼
                    ┌────────┐            ┌───────────┐
                    │   S3   │            │ publisher │ (в составе worker)
                    └────────┘            └─────┬─────┘
                         ▲                      │ outbox → RabbitMQ
                         │                      ▼
                         │               ┌────────────┐
                         └───────────────│  consumer  │────▶ PostgreSQL
                          миниатюры      └────────────┘      status = ready
                          100x100
                          300x300
```

1. `server` кладёт оригинал в S3, затем в одной транзакции пишет запись аватарки и событие в таблицу `outbox`.
2. `publisher` (горутина в воркере) вычитывает неопубликованные события из `outbox` и публикует их в RabbitMQ.
3. `consumer` обрабатывает события: генерирует миниатюры `100x100`/`300x300` (параллельно) и загружает их в S3, либо удаляет файлы. Статусы (`processing_status`: pending → running → success/failed) обновляются в БД.
4. Сообщения, обработанные с ошибкой, отправляются в DLQ.

### Топология в Kubernetes

```
   Пользователь
        │
        ▼
   ┌──────────┐      ┌──────────────┐      ┌────────────────────┐
   │ Ingress  │─────▶│   Service    │─────▶│ Deployment server  │◀── HPA 2..10
   │  :80     │      │ ClusterIP:80 │      │     3 реплики      │    CPU 70%
   └──────────┘      └──────────────┘      └─────────┬──────────┘    RAM 80%
                                                     │
   ┌────────────────────┐                            │
   │ Deployment worker  │──────────────┬─────────────┘
   │     2 реплики      │              │
   └────────────────────┘              ▼
                     ┌──────────────┬──────────────┬──────────────┐
                     │  PostgreSQL  │    MinIO     │   RabbitMQ   │
                     └──────────────┴──────────────┴──────────────┘
```

Внешний трафик доходит только до server; worker берёт работу из очереди и не имеет ни Service, ни Ingress. Конфигурация приходит из ConfigMap и Secret, автомасштабирование настроено только для server.

### Наблюдаемость

```
   server ──┐
            ├── OTLP :4317 ──▶ ┌────────────────┐ ──▶ Jaeger      (traces)
   worker ──┘                  │ OTel Collector │ ──▶ Loki        (logs)
                               └────────────────┘ ──▶ :8889       (metrics)
                                                        ▲
                                                        │ scrape
                                                  ┌────────────┐
                                                  │ Prometheus │
                                                  └────────────┘

   Jaeger + Loki + Prometheus ──▶ Grafana
```

Метрики идут двумя путями: приложение отправляет телеметрию по OTLP в коллектор (Prometheus скрейпит его на `:8889`) и параллельно отдаёт те же инструменты на `:9100/metrics`, откуда Prometheus забирает их напрямую с подов. Второй путь работает, даже если коллектор недоступен.

Подробные диаграммы, таблица объектов чарта и раздел безопасности — в [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

1. `server` кладёт оригинал в S3, затем в одной транзакции пишет запись аватарки и событие в таблицу `outbox`.
2. `publisher` (горутина в воркере) вычитывает неопубликованные события из `outbox` и публикует их в RabbitMQ.
3. `consumer` обрабатывает события: генерирует миниатюры `100x100`/`300x300` (параллельно) и загружает их в S3, либо удаляет файлы. Статусы (`processing_status`: pending → running → success/failed) обновляются в БД.
4. Сообщения, обработанные с ошибкой, отправляются в DLQ.

## Тестирование

```bash
make test              # unit-тесты с -race
make coverage-percent  # общий процент покрытия
```

Покрытие unit-тестами — **~60%** (требование ТЗ: >50%). Пакеты, требующие живой инфраструктуры (`s3`) и точки входа (`cmd`), исключены из подсчёта.

## Веб-интерфейс

Одностраничная форма загрузки доступна по адресу `http://localhost:8080/web/upload` (файл `web/static/index.html`). Интерфейс можно адаптировать или заменить на собственный фронтенд.
