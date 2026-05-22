# Vespera — сервис бесплатной передачи вещей

> Отдай то, что не нужно. Забери то, что нужно. Бесплатно.

Мобильное веб-приложение для безвозмездной передачи вещей: мебель, техника, одежда, детские товары, стройматериалы. Аналог корейского Daangn (당근마켓) для рынка СНГ.

---

## Стек

### Backend
| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.26 |
| HTTP роутер | Chi v5 |
| База данных | PostgreSQL 16 |
| ORM / драйвер | sqlx + lib/pq |
| Миграции | goose |
| Аутентификация | JWT (golang-jwt v5) |
| Хеширование | bcrypt |
| Документация API | Swagger (swaggo) |
| Контейнеризация | Docker Compose |

### Frontend
| Компонент | Технология |
|-----------|-----------|
| Фреймворк | React 18 + TypeScript |
| Сборщик | Vite |
| Стили | Tailwind CSS |
| Роутинг | React Router v6 |
| Стейт | Zustand |
| Запросы | TanStack Query v5 + axios |
| UI-иконки | lucide-react |
| Веб-сервер | Nginx |

---

## Функциональность

- **Авторизация** — регистрация/логин по номеру телефона + JWT
- **Объявления** — создание, редактирование, удаление, фото-галерея, фильтры по городу / категории / району
- **Бронирование** — покупатель отправляет заявку → продавец подтверждает или отклоняет
- **Сообщения** — покупатель пишет продавцу напрямую с карточки объявления
- **Уведомления** — push-уведомления о новых заявках и статусе брони, счётчик непрочитанных
- **Профиль** — имя, аватар (загрузка файла или URL), роль, история объявлений
- **Управление объявлениями** — статусы «отдано» / «забронировано», список входящих заявок

---

## Архитектура

```
Browser (React SPA)
       ↓ HTTPS / JSON
    Nginx (80/443)
       ↓ /api/v1/* proxy
  Go API (Chi v5)
    ├── Handler   — HTTP, валидация запроса
    ├── Service   — бизнес-логика
    ├── Repository — SQL через sqlx
    └── PostgreSQL 16
```

### Структура проекта

```
vespera/
├── backend/masterme/
│   ├── cmd/api/main.go          # точка входа, DI, запуск
│   ├── config/                  # конфиг из ENV
│   ├── internal/
│   │   ├── handler/             # HTTP хендлеры
│   │   ├── service/             # бизнес-логика
│   │   ├── repository/          # SQL запросы
│   │   ├── model/               # структуры данных
│   │   └── middleware/          # JWT auth middleware
│   ├── migrations/              # goose SQL миграции
│   ├── Dockerfile
│   └── tools.go                 # удерживает goose в go.mod
├── frontend/
│   ├── src/
│   │   ├── pages/               # home, listing, profile, notifications, auth
│   │   ├── components/          # ListingCard, BottomSheet, Toast, StatusBar
│   │   ├── lib/                 # queries.ts (TanStack), utils.ts
│   │   ├── store/               # Zustand (auth)
│   │   ├── types/               # TypeScript типы API
│   │   └── api/                 # axios client
│   ├── Dockerfile
│   └── nginx.conf
├── docker-compose.yml
├── .env.example
└── README.md
```

---

## База данных

```
users            — аккаунты (phone, password_hash, role, name, avatar)
listings         — объявления (title, category, city, district, photos[])
bookings         — заявки на бронь (buyer→seller, status: pending/approved/declined)
inbox_messages   — сообщения от покупателей продавцам
notifications    — уведомления (тип, прочитано/нет, привязка к объявлению)
```

---

## API

**Base URL:** `http://localhost:8080/api/v1`  
**Swagger UI:** `http://localhost:8080/swagger/index.html`

### Публичные
```
POST /auth/register    — регистрация
POST /auth/login       — логин → JWT
```

### Приватные (Authorization: Bearer <token>)
```
GET/PUT  /profile

GET      /listings
GET      /listings/{id}
POST     /listings
PUT      /listings/{id}
DELETE   /listings/{id}

POST     /bookings
GET      /bookings?role=seller|buyer
GET      /bookings/listing/{listingID}
PATCH    /bookings/{id}              — approve / decline

POST     /messages
GET      /messages/inbox
GET      /messages/sent

GET      /notifications
GET      /notifications/unread-count
PUT      /notifications/read
```

---

## Запуск

```bash
# 1. Клонировать
git clone https://github.com/Qwantum911/vespera.git
cd vespera

# 2. Создать .env из примера
cp .env.example .env
# Заполнить JWT_SECRET длинной случайной строкой

# 3. Запустить (сборка + миграции + старт)
docker compose up --build
```

Приложение будет доступно на `http://localhost` (или порт из `APP_PORT`).  
Миграции применяются автоматически при старте контейнера.

---

## Безопасность

- Пароли — bcrypt `DefaultCost`
- JWT — 24 часа, `user_id` + `phone` + `role` в claims
- `password_hash` → `json:"-"`, никогда не возвращается в ответе
- Владелец ресурса проверяется на уровне сервиса → `403` для чужих
- Аватары обрезаются до 200 КБ на бэкенде — защита от раздутых ответов
- SQL — только параметризованные запросы (`$1, $2...`)

---

## Деплой

Любой Linux VPS с Docker:

```bash
# На сервере
git clone https://github.com/Qwantum911/vespera.git
cd vespera
cp .env.example .env && nano .env   # задать JWT_SECRET + пароли
docker compose up -d --build
```

Для HTTPS — поставить Nginx/Caddy перед контейнером и выпустить Let's Encrypt.

---

*Go + React + PostgreSQL + Docker Compose*
