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
├── docker/Dockerfile            # Multi-stage сборка server + worker
├── docker-compose.yml           # Локальное окружение
└── Makefile                     # Тесты и покрытие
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

### Локальный запуск без Docker

```bash
go mod tidy
go run ./cmd/server   # HTTP-сервер
go run ./cmd/worker   # Воркер обработки изображений
```

## Конфигурация

Приложение настраивается через переменные окружения:

| Переменная       | Назначение                               | Пример                                                        |
| ---------------- | ---------------------------------------- | ------------------------------------------------------------- |
| `SERVER_ADDR`    | Адрес HTTP-сервера                       | `:8080`                                                       |
| `DATABASE_DSN`   | Строка подключения к PostgreSQL          | `postgres://avatars:avatars@postgres:5432/avatars?sslmode=disable` |
| `RABBITMQ_URL`   | Строка подключения к RabbitMQ            | `amqp://guest:guest@rabbitmq:5672/`                           |
| `S3_ENDPOINT`    | Адрес S3/MinIO                           | `minio:9000`                                                 |
| `S3_ACCESS_KEY`  | Ключ доступа S3                          | `minioadmin`                                                 |
| `S3_SECRET_KEY`  | Секретный ключ S3                        | `minioadmin`                                                 |
| `S3_BUCKET`      | Бакет для аватарок                       | `avatars`                                                    |
| `S3_REGION`      | Регион S3                                | `us-east-1`                                                  |
| `S3_USE_SSL`     | Использовать TLS для S3                  | `false`                                                      |

## API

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

## Архитектура обработки

```
                 ┌──────────┐   tx    ┌────────────┐
   POST /avatars │  server  │────────▶│ PostgreSQL │ (avatars + outbox)
                 └────┬─────┘         └────────────┘
                      │ upload
                      ▼
                 ┌────────┐            ┌──────────┐
                 │   S3   │            │ publisher│ (в составе worker)
                 └────────┘            └────┬─────┘
                                            │ outbox → RabbitMQ
                                            ▼
                                     ┌────────────┐   resize/delete
                                     │  consumer  │────────────────▶ S3 + PostgreSQL
                                     └────────────┘
```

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
