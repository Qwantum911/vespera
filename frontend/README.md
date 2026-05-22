# Vespera — Frontend

Веб-версия мобильного приложения **Vespera** — платформы для бесплатной передачи вещей между жителями Узбекистана.

> Аналог корейского Daangn (당근마켓). Никаких денег, только безвозмездная отдача.

---

## Стек

| Технология | Зачем |
|---|---|
| **React 18 + TypeScript** | Компонентный UI с типами |
| **Vite** | Мгновенный dev-сервер, быстрый билд |
| **React Router v6** | Файловый роутинг, guards |
| **TanStack Query v5** | Кеш API, авто-рефетч, stale-while-revalidate |
| **Zustand + localStorage** | Auth-стор, сессия переживает перезагрузку страницы |
| **React Hook Form + Zod** | Валидация форм без лишних ре-рендеров |
| **Axios** | Интерсептор токена, редирект при 401 |
| **Tailwind CSS v3** | Утилитарные стили, мобильный дизайн |
| **Lucide React** | Иконки |

---

## Быстрый старт

### 1. Запустить бэкенд

```bash
cd ../backend/masterme

# Поднять PostgreSQL
docker compose up -d

# Применить миграции
export $(cat .env | xargs)
goose -dir migrations postgres "$DB_DSN" up

# Запустить сервер
go run cmd/api/main.go
# → Server: http://localhost:8080
```

### 2. Запустить фронтенд

```bash
cd frontend
npm install
npm run dev
# → http://localhost:5173
```

Открой [http://localhost:5173](http://localhost:5173) в браузере — увидишь телефонный фрейм с приложением.

---

## Переменные окружения

Создавать `.env` не нужно — прокси настроен в `vite.config.ts`:

```
/api → http://localhost:8080/api
```

Если бэкенд на другом хосте/порту — измени `target` в `vite.config.ts`:

```ts
proxy: {
  '/api': {
    target: 'http://MY_SERVER:8080',
    changeOrigin: true,
  },
},
```

---

## Структура проекта

```
frontend/
├── src/
│   ├── api/
│   │   └── client.ts          # Axios instance + интерсепторы
│   ├── components/
│   │   ├── BottomNav.tsx       # Нижняя навигация с 5 вкладками
│   │   ├── BottomSheet.tsx     # Переиспользуемый bottom-sheet
│   │   ├── ListingCard.tsx     # Карточка объявления в ленте
│   │   ├── AdBanner.tsx        # Нативный рекламный блок
│   │   ├── SkeletonCard.tsx    # Скелетон при загрузке
│   │   ├── EmptyState.tsx      # Экран «нет данных»
│   │   ├── CategoryChips.tsx   # Горизонтальный фильтр по категориям
│   │   ├── StatusBar.tsx       # Имитация статус-бара телефона
│   │   └── Toast.tsx           # Уведомления (успех / ошибка)
│   ├── layouts/
│   │   ├── AppLayout.tsx       # Layout авторизованной части
│   │   └── AuthLayout.tsx      # Layout страниц входа/регистрации
│   ├── lib/
│   │   ├── queries.ts          # TanStack Query хуки
│   │   ├── schemas.ts          # Zod схемы валидации
│   │   └── utils.ts            # timeAgo, getCategoryPlaceholder, cn
│   ├── pages/
│   │   ├── auth/
│   │   │   ├── LoginPage.tsx
│   │   │   └── RegisterPage.tsx
│   │   ├── home/
│   │   │   └── HomePage.tsx    # Лента с фильтрами и рекламой
│   │   ├── listing/
│   │   │   ├── ListingDetailPage.tsx
│   │   │   └── ListingFormPage.tsx  # Создание и редактирование
│   │   ├── chat/
│   │   │   └── ChatPanel.tsx   # Bottom sheet чатов (макет)
│   │   ├── notifications/
│   │   │   └── NotificationsPanel.tsx
│   │   └── profile/
│   │       ├── ProfilePanel.tsx
│   │       └── MyListingsPanel.tsx
│   ├── store/
│   │   └── auth.ts             # Zustand store, JWT decode, persist
│   ├── types/
│   │   └── api.ts              # TypeScript типы контракта API
│   ├── App.tsx                 # Роутер + провайдеры
│   ├── main.tsx
│   └── index.css
├── vite.config.ts
├── tailwind.config.js
├── tsconfig.json
└── package.json
```

---

## Экраны

| Экран | Путь | Описание |
|---|---|---|
| Вход | `/login` | Форма логина, кнопки OAuth (макет) |
| Регистрация | `/register` | Телефон + пароль + выбор роли |
| Лента | `/` | Карточки объявлений + реклама каждые 5 |
| Объявление | `/listings/:id` | Фото, описание, кнопки владельца |
| Создание | `/listings/new` | Форма с фото (URL), категорией, адресом |
| Редактирование | `/listings/:id/edit` | Та же форма, предзаполнена |
| Чат | *(bottom sheet)* | Входящие / Исходящие (макет данных) |
| Уведомления | *(bottom sheet)* | Список уведомлений (макет данных) |
| Профиль | *(bottom sheet)* | Аватар, мои вещи, выход |
| Мои объявления | *(bottom sheet)* | Список с действиями: редактировать / удалить |

---

## Мобильный фрейм

На десктопе приложение отображается в **телефонном фрейме** (390×844 px).  
На мобильных устройствах (<480px) фрейм убирается и занимает весь экран.

---

## Команды

```bash
npm run dev      # Dev-сервер с HMR на :5173
npm run build    # Production-билд в dist/
npm run preview  # Просмотр билда локально
```

---

## Ограничения бэкенда (актуально на май 2026)

| Фича | Статус | Обходное решение |
|---|---|---|
| Загрузка файлов (фото) | ❌ | Поле `photos[]` принимает URL-строки |
| Фильтрация на сервере | ❌ | Фильтрация на клиенте |
| Пагинация | ❌ | Загружается весь список |
| `GET /users/me` | ❌ | Данные читаются из JWT-payload |
| Чат (реальный) | ❌ | Показываются моковые данные |
| Push-уведомления | ❌ | Показываются моковые данные |

---

## API

Base URL (через прокси): `/api/v1`

```
POST /api/v1/auth/register    — регистрация
POST /api/v1/auth/login       — логин → JWT

GET    /api/v1/listings       — лента (требует Authorization)
GET    /api/v1/listings/:id   — объявление
POST   /api/v1/listings       — создать
PUT    /api/v1/listings/:id   — обновить (только владелец)
DELETE /api/v1/listings/:id   — удалить (только владелец)
```

Swagger UI бэкенда: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
