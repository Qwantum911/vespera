# MasterMe

> Сервис бесплатной передачи вещей в Узбекистане

---

## Идея

В Узбекистане миллионы людей избавляются от ненужных вещей через знакомых, Telegram-чаты и OLX. Это неудобно, непрозрачно и занимает время.

**MasterMe** — приложение где можно отдать или забрать вещи бесплатно. Никаких сделок за деньги, никакого обмена. Только безвозмездная передача: мебель, техника, одежда, детские товары, стройматериалы.

Люди которые хотят избавиться от дивана — и люди которые не могут позволить себе новый — находят друг друга в одном месте.

### Монетизация

Реклама в ленте объявлений. Нативные блоки между карточками — не раздражают, не требуют крестика через 5 секунд. Рекламодатель платит за кампанию, система считает просмотры. Чем больше пользователей — тем выше тариф.

**Почему это работает:**
- Нет платёжной системы → быстрый запуск
- Халявщиков много → высокая конверсия в пользователей
- Нативная реклама → низкое раздражение, высокий CTR
- Аналог — корейский Daangn (당근마켓), вырос в компанию с оценкой $3 млрд

---

## Стек

### Backend
| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.26 |
| HTTP роутер | Chi v5 |
| База данных | PostgreSQL 16 |
| Драйвер БД | sqlx + lib/pq |
| Миграции | goose |
| Аутентификация | JWT (golang-jwt/jwt/v5) |
| Хеширование | bcrypt |
| UUID | google/uuid |
| Документация API | Swagger (swaggo/swag) |
| Контейнеризация | Docker Compose |

### Frontend (планируется)
| Компонент | Технология |
|-----------|-----------|
| Фреймворк | React Native + Expo |
| Навигация | expo-router |
| Стейт | Zustand |
| Запросы | TanStack Query + axios |
| UI | NativeWind + gluestack-ui |
| Формы | react-hook-form + zod |
| Карты | react-native-maps |

---

## Архитектура

```
Клиент (мобильное приложение)
        ↓ HTTP JSON
┌─────────────────────────────┐
│         Handler             │  ← принимает запрос, отдаёт ответ
├─────────────────────────────┤
│         Service             │  ← бизнес-логика, валидация
├─────────────────────────────┤
│        Repository           │  ← SQL запросы к БД
├─────────────────────────────┤
│        PostgreSQL           │  ← хранит данные
└─────────────────────────────┘
```

### Структура проекта

```
masterme/
├── cmd/api/main.go              # точка входа, DI, запуск сервера
├── config/config.go             # конфиг из env переменных
├── internal/
│   ├── handler/                 # HTTP хендлеры
│   │   ├── auth_handler.go
│   │   └── listing_handler.go
│   ├── service/                 # бизнес-логика
│   │   ├── auth_service.go
│   │   └── listing_service.go
│   ├── repository/              # запросы к БД
│   │   ├── user_repo.go
│   │   └── listing_repo.go
│   ├── model/                   # структуры данных
│   │   ├── user.go
│   │   ├── auth.go
│   │   ├── listing.go
│   │   └── listing_schemas.go
│   └── middleware/              # JWT middleware
│       ├── auth.go
│       └── ctx.go
├── migrations/
│   ├── 001_create_users.sql
│   └── 002_create_listings.sql
├── docs/                        # Swagger (автогенерация)
├── docker-compose.yml
├── go.mod
└── .env
```

---

## База данных

### users

```sql
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone         VARCHAR(32) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          VARCHAR(16) NOT NULL CHECK (role IN ('client', 'master')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### listings

```sql
CREATE TABLE listings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    category    VARCHAR(50) NOT NULL CHECK (category IN (
                    'мебель', 'техника', 'одежда',
                    'детское', 'стройматериалы', 'другое'
                )),
    city        VARCHAR(100) NOT NULL,
    district    VARCHAR(100) NOT NULL,
    photos      TEXT[] NOT NULL DEFAULT '{}',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_listings_user_id  ON listings(user_id);
CREATE INDEX idx_listings_city     ON listings(city);
CREATE INDEX idx_listings_category ON listings(category);
```

Оба объекта имеют триггер `set_updated_at` — автоматически обновляет `updated_at` при каждом UPDATE.

---

## API

**Base URL:** `http://localhost:8080`  
**Swagger UI:** `http://localhost:8080/swagger/index.html`

### Публичные эндпоинты

```
GET  /health                     → health check
POST /api/v1/auth/register       → регистрация
POST /api/v1/auth/login          → логин, возвращает JWT
```

**Регистрация:**
```json
POST /api/v1/auth/register
{
  "phone": "+998901234567",
  "password": "secret123",
  "role": "client"
}

// 201 Created
{"message": "user registered"}
```

**Логин:**
```json
POST /api/v1/auth/login
{
  "phone": "+998901234567",
  "password": "secret123"
}

// 200 OK
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer"
}
```

### Приватные эндпоинты

> Требуют заголовок: `Authorization: Bearer <token>`

```
GET    /api/v1/listings          → список всех активных объявлений
GET    /api/v1/listings/{id}     → одно объявление
POST   /api/v1/listings          → создать объявление
PUT    /api/v1/listings/{id}     → обновить своё объявление
DELETE /api/v1/listings/{id}     → удалить своё объявление
```

**Создать объявление:**
```json
POST /api/v1/listings
Authorization: Bearer eyJ...

{
  "title": "Отдам диван",
  "description": "Хороший диван, самовывоз Чиланзар",
  "category": "мебель",
  "city": "Ташкент",
  "district": "Чиланзар",
  "photos": []
}

// 201 Created
{
  "id": "27d6aca5-32d3-4ded-853b-177ebe62ab81",
  "user_id": "6e2e4d38-e568-4c11-a6e2-3d7ebbb093d4",
  "title": "Отдам диван",
  "description": "Хороший диван, самовывоз Чиланзар",
  "category": "мебель",
  "city": "Ташкент",
  "district": "Чиланзар",
  "photos": [],
  "is_active": true,
  "created_at": "2026-05-09T10:39:56Z",
  "updated_at": "2026-05-09T10:39:56Z"
}
```

### Коды ответов

| Код | Значение |
|-----|----------|
| 200 | OK |
| 201 | Создано |
| 204 | Удалено |
| 400 | Невалидный запрос |
| 401 | Не авторизован |
| 403 | Нет доступа (чужой ресурс) |
| 404 | Не найдено |
| 409 | Конфликт (телефон уже зарегистрирован) |
| 500 | Внутренняя ошибка |

---

## Безопасность

- Пароли хешируются через `bcrypt` с `DefaultCost`
- JWT токен живёт 24 часа, содержит `user_id`, `phone`, `role`
- `password_hash` помечен `json:"-"` — никогда не попадает в ответ
- Приватные роуты защищены middleware — невалидный токен → `401`
- Владелец объявления проверяется в сервисе — чужое → `403`
- SQL инъекции исключены — плейсхолдеры `$1, $2...`
- `DisallowUnknownFields` в JSON декодере

---

## Запуск локально

```bash
# 1. Клонировать
git clone https://github.com/Qwantum911/masterme.git
cd masterme

# 2. Создать .env
cat > .env << 'EOF'
DB_DSN=postgres://masterme:masterme@localhost:5432/masterme?sslmode=disable
JWT_SECRET=supersecretkey
PORT=8080
EOF

# 3. Поднять PostgreSQL
docker compose up -d

# 4. Применить миграции
export $(cat .env | xargs)
goose -dir migrations postgres "$DB_DSN" up

# 5. Запустить
go run cmd/api/main.go
```

---

feature/listings-tests
Краткое ТЗ и сценарные матрицы также в [FOR_TESTER.md](FOR_TESTER.md).  
Реестр кейсов и QA-отчёт: [TEST_CASES.md](TEST_CASES.md), [TEST_REPORT.md](TEST_REPORT.md).

### Unit (миграции не нужны)

Запуск только бизнес-логики listings + HTTP handler с in-memory store:

```bash
go test ./internal/service/... ./internal/handler/... -count=1
```

На Windows флаг `-race` часто требует `CGO_ENABLED=1`; в Linux CI имеет смысл прогонять `go test -race` отдельным job.

### Интеграция (PostgreSQL через testcontainers)

Тег `integration` включает файл `internal/repository/listing_repo_integration_test.go`, который применяет `migrations/001_create_users.sql` и `migrations/002_create_listings.sql` в реальном Postgres 16.

Требования:

- **Docker Engine** (Docker Desktop на Windows с запущенным демоном; на Linux — `docker` в PATH).
- Для WSL: включить интеграцию Docker ↔ WSL и убедиться, что `docker version` показывает доступный **Server**.

```bash
go test ./internal/repository/... -tags integration -timeout 15m -count=1
```

Если Docker недоступен, testcontainers ставит соответствующие **`SKIP`** (см. лог диагностики).

### End-to-End listings (полный роутер + Postgres)

Пакет `e2e` поднимает `httptest.Server` на chi с тем же разделением публичных и приватных маршрутов, что и `cmd/api`:

```bash
go test ./e2e/... -tags integration -timeout 25m -count=1
```

При отказе Docker выполняются проверки `docker version`, `docker ps`, на Windows дополнительно `wsl --status`, затем тесты с **явным SKIP** и подсказкой по запуску демона.

### Полный регресс с интеграцией

```bash
go test ./... -tags integration -timeout 30m -count=1
```

Существующий пакет `internal/e2e` (авторизация на in-memory store) по-прежнему запускается без Postgres.
=======
## Git Flow

```bash
# Новая задача
git checkout -b feature/название

# Коммит
git add .
git commit -m "feat: что сделал"

# Пуш и PR
git push origin feature/название
# → GitHub → New Pull Request → main
```

**Соглашение по коммитам:**
- `feat:` — новая функциональность
- `fix:` — исправление бага
- `merge:` — разрешение конфликта
- `refactor:` — рефакторинг

---

## Backlog

### Критично (MVP)
- [ ] Читать `user_id` из JWT контекста в listings хендлере
- [ ] Фильтрация объявлений по городу, категории, району
- [ ] Пагинация в `GET /api/v1/listings`

### Важно
- [ ] Загрузка фотографий (S3 / MinIO)
- [ ] Профиль пользователя `GET/PUT /api/v1/profile`
- [ ] Swagger аннотации для listings
- [ ] Тесты для listings модуля

### Монетизация
- [ ] Модель рекламных блоков
- [ ] Счётчик просмотров (объявления + реклама)
- [ ] Аналитика для рекламодателей
- [ ] Кабинет рекламодателя

### Планируется
- [ ] Система жалоб и модерация
- [ ] Геолокация (район на карте)
- [ ] Push уведомления
- [ ] Верификация номера телефона (SMS)
- [ ] Чат между пользователями

---

## Команда

| Роль | Задачи |
|------|--------|
| Даниэль | Backend — инфраструктура, listings CRUD |
| Влад | Backend — auth модуль, JWT middleware |
| Аркадий | Frontend 
| Виталик | Tester
---

*Последнее обновление: май 2026*
main
