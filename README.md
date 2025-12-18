# Online Subscriptions Service

REST API для агрегации данных об онлайн-подписках пользователей.

## Требования

- Go 1.23+
- Docker & Docker Compose
- PostgreSQL 17+ (или через Docker)

## Быстрый старт

### Запуск через Docker Compose

1. Создайте файл `.env` из примера (опционально, если нужны кастомные настройки):
```bash
cp env.example .env
```

2. Запустите сервис:
```bash
docker-compose up --build
```

3. Сервис будет доступен на `http://localhost:8080`

После запуска в логах будут показаны доступные URL:
- API: `http://localhost:8080/api/v1`
- Swagger UI: `http://localhost:8080/swagger/index.html`
- Health check: `http://localhost:8080/health`

### Локальный запуск

1. Скопируйте `env.example` в `.env` и настройте переменные:
```bash
cp env.example .env
```

2. В `.env` измените `DATABASE_URL` на:
```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable
```

3. Запустите PostgreSQL:
```bash
docker-compose up db -d
```

4. Запустите сервис:
```bash
go run cmd/main/main.go
```

## API Endpoints

### Подписки (CRUDL)

| Метод  | Endpoint                  | Описание                           |
|--------|---------------------------|------------------------------------|
| POST   | `/api/v1/subscriptions`   | Создать подписку                   |
| GET    | `/api/v1/subscriptions`   | Список подписок (по user_id)       |
| GET    | `/api/v1/subscriptions/{id}` | Получить подписку по ID         |
| PUT    | `/api/v1/subscriptions/{id}` | Обновить подписку               |
| DELETE | `/api/v1/subscriptions/{id}` | Удалить подписку                |

### Агрегация

| Метод | Endpoint                          | Описание                              |
|-------|-----------------------------------|---------------------------------------|
| GET   | `/api/v1/subscriptions/total-cost` | Сумма подписок за период             |

### Служебные

| Метод | Endpoint    | Описание        |
|-------|-------------|-----------------|
| GET   | `/health`   | Health check    |
| GET   | `/swagger/*`| Swagger UI      |

## Примеры запросов

### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Список подписок пользователя

```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

### Сумма подписок за период

```bash
curl "http://localhost:8080/api/v1/subscriptions/total-cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&period_start=01-2025&period_end=12-2025"
```

### С фильтрацией по сервису

```bash
curl "http://localhost:8080/api/v1/subscriptions/total-cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&period_start=01-2025&period_end=12-2025&service_name=Yandex%20Plus"
```

## Формат даты

Все даты передаются в формате `MM-YYYY`:
- `07-2025` — июль 2025
- `01-2024` — январь 2024

**Важно:**
- Дата начала подписки (`start_date`) — обязательный параметр
- Дата окончания подписки (`end_date`) — опциональный параметр. Если не указана, подписка считается бесконечной
- При расчете суммы подписок учитываются только подписки, которые пересекаются с указанным периодом

## Swagger документация

После запуска сервиса Swagger UI доступен по адресу:
```
http://localhost:8080/swagger/index.html
```

Swagger JSON доступен по адресу:
```
http://localhost:8080/swagger/doc.json
```

**Примечание:** Для перегенерации Swagger документации после изменений:
```bash
swag init -g cmd/main/main.go -o docs --parseDependency --parseInternal
```

## Конфигурация

### Переменные окружения приложения

| Переменная        | Описание                     | По умолчанию |
|-------------------|------------------------------|--------------|
| `DATABASE_URL`    | URL подключения к PostgreSQL | -            |
| `PORT`            | Порт сервера                 | 8080         |
| `LOG_FORMAT`      | Формат логов (console/json)  | console      |
| `LOG_LEVEL`       | Уровень логов                | info         |

### Переменные окружения PostgreSQL (для Docker Compose)

| Переменная        | Описание                          | По умолчанию    |
|-------------------|-----------------------------------|-----------------|
| `POSTGRES_USER`   | Имя пользователя PostgreSQL       | postgres        |
| `POSTGRES_PASSWORD` | Пароль пользователя PostgreSQL  | postgres        |
| `POSTGRES_DB`     | Название базы данных              | subscriptions   |
| `POSTGRES_PORT`   | Порт PostgreSQL на хосте          | 5432            |

**Примечание:** Переменные окружения читаются из `.env` файла, расположенного в корне проекта (там же, где `docker-compose.yml`). Скопируйте `env.example` в `.env` и настройте нужные значения.

## Структура проекта

```
├── cmd/main/           # Точка входа приложения
├── internal/
│   ├── config/         # Конфигурация, логгер, подключение к БД
│   ├── gen/subscription/ # Сгенерированный код sqlc
│   ├── db/subscription/  # SQL запросы для sqlc
│   └── subscription/     # Домен подписок
│       ├── handler/      # HTTP handlers
│       ├── service/      # Бизнес-логика
│       ├── repository/   # Слой данных
│       └── subrouter.go  # Настройка роутера с middleware
├── server/http/        # HTTP сервер
├── migrations/         # SQL миграции (000_create_database.sql, 001_init.sql)
├── docs/               # Swagger документация (генерируется автоматически)
├── sqlc.yaml           # Конфигурация sqlc
├── docker-compose.yml  # Docker Compose конфигурация
├── Dockerfile          # Docker образ приложения
├── env.example         # Пример файла с переменными окружения
└── README.md           # Документация проекта
```

## Технологии

- **Go 1.23** — язык программирования
- **Chi** — HTTP роутер
- **sqlc** — генерация типобезопасного кода для SQL
- **pgx** — PostgreSQL драйвер
- **zerolog** — структурированное логирование
- **Swagger** — документация API
- **Docker** — контейнеризация

