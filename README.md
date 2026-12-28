# PulseCRM - Production-Ready CRM Boilerplate

Стартовый шаблон для построения CRM-систем на базе **Go (Gin + GORM + Clean Architecture)** и **React (TypeScript + Tailwind CSS + Feature-Sliced Design)** с полным инфраструктурным контуром: **PostgreSQL**, **Redis**, **Kafka (KRaft)**, **MinIO (S3)**, **Traefik v3**, **Docker Compose** и **GitHub Actions CI/CD**.

## Стек и архитектура

### Backend (`backend/` - Clean Architecture)
- **Go 1.25 + Gin + GORM**
- `internal/domain` - чистые сущности, RBAC-матрица, доменные ошибки, события и порты (без зависимостей от фреймворков и БД)
- `internal/usecase` - бизнес-логика, валидация, запись системной истории активности, публикация событий в Kafka и инвалидация кэша
- `internal/infrastructure` - адаптеры PostgreSQL/GORM, Redis (кэш аналитики + хранилище и ротация refresh-токенов), Kafka producer/consumer (топики `crm.events` и `crm.reminders`), YooKassa API v3 (плюс mock-режим для локальной разработки), SMTP mailer (STARTTLS/TLS), JWT/bcrypt, slog
- `internal/delivery/http` - Gin роутер, JWT + RBAC middleware, единый формат ответов и health-пробы (`/healthz`, `/readyz`)
- `cmd/api` - HTTP-сервер, Kafka consumer, фоновый воркер напоминаний по задачам и graceful shutdown
- `cmd/seed` - идемпотентный сидер демо-данных

### Frontend (`frontend/` - Feature-Sliced Design)
- **React 19 + TypeScript + Vite + Tailwind CSS v4 + TanStack Query**
- Строгое разделение слоев `app` -> `pages` -> `widgets` -> `features` -> `entities` -> `shared`
- Автоматическая проверка границ FSD-импортов через `eslint.config.js`
- HTTP-клиент с автоматическим обновлением access-токена по refresh-токену при `401`

### Инфраструктура
- **Traefik v3** - reverse proxy (`/` -> frontend, `/api` -> backend), rate limiting и security headers
- **PostgreSQL 16** - основное хранилище (плюс референсная SQL-миграция в `backend/migrations/`)
- **Redis 7** - кэш дашборда и хранение/отзыв refresh-токенов
- **Apache Kafka 3.9 (KRaft)** - шина доменных событий (`deal.created`, `deal.stage_changed`, `task.completed`, `task.reminder_due`, `payment.succeeded`) без ZooKeeper
- **MinIO (`moverq/minio-legacy:v1.0`)** - S3-совместимое объектное хранилище с полноценной legacy Admin Console (`:9000` S3 API, `:9001` базовый UI, `:9002` полная админка) и автосозданием бакета `crm-uploads` через `minio-init`
- **Mailpit (dev compose)** - локальный SMTP-сервер (`:1025`) и веб-интерфейс (`http://localhost:8025`) для просмотра исходящих писем
- **Ansible (`infrastructure/ansible/`)** - playbooks и роли (`common`, `docker`, `crm_app`, `pg_backup`) для bootstrap серверов, прод-деплоя с Let's Encrypt и бэкапов PostgreSQL

## Включенные CRM-модули
1. **Авторизация и RBAC** - регистрация, вход, ротация refresh-токенов, роли `admin`, `manager`, `viewer`, управление ролями в UI
2. **Лиды и сделки** - настраиваемая воронка продаж, Drag-and-Drop канбан и табличный вид, автоматическая запись смен этапов в ленту активности
3. **Компании и контакты** - карточки со связанными сущностями и сквозной историей активности (звонки, письма, встречи, заметки, системные события)
4. **Задачи и напоминания** - фильтры (все / мои / просроченные / выполненные), приоритеты, планировщик напоминаний с публикацией в Kafka и отправкой по SMTP
5. **Дашборд и аналитика** - KPI по воронке, выигранной выручке, конверсии, просроченным задачам и графику этапов с кэшированием в Redis
6. **Оплаты (ЮKassa) и SMTP** - выставление счетов по сделкам, ссылки на оплату, webhook `/api/v1/webhooks/yookassa`, автоматические письма-квитанции и отправка писем контактам из CRM

## Быстрый старт (Docker Compose)

```bash
cp .env.example .env
make up
```

После запуска:
- **CRM UI + API (через Traefik):** `http://localhost`
- **Swagger UI (OpenAPI 3.0):** `http://localhost/swagger/` (`http://localhost/swagger/openapi.yaml`)
- **MinIO Admin Console (полная админка):** `http://localhost:9002` (S3 API на `http://localhost:9000`, базовый UI на `http://localhost:9001`, логин/пароль из `.env`: `minioadmin` / `minioadmin123`)
- **Traefik Dashboard:** `http://localhost:8081`

### Демо-аккаунты (создаются автоматически при `SEED_ON_STARTUP=true`)
| Роль | Email | Пароль | Права |
| --- | --- | --- | --- |
| Admin | `admin@crm.local` | `Admin123!` | Полный доступ + управление ролями |
| Manager | `manager@crm.local` | `Manager123!` | CRUD по CRM-сущностям, без управления ролями |
| Viewer | `viewer@crm.local` | `Viewer123!` | Только просмотр |

## Локальная разработка (hot-reload)

```bash
# 1. Поднять Postgres, Redis, Kafka, MinIO и Mailpit
make infra-up

# 2. В первом терминале запустить Go API (с автомиграцией и сидом)
AUTO_MIGRATE=true SEED_ON_STARTUP=true make dev-backend

# 3. Во втором терминале запустить React dev-сервер (проксирует /api на :8080)
cd frontend && npm install && npm run dev
```

## Тесты и проверки

```bash
make test   # go test -race ./... && vitest run
make lint   # go vet ./... && eslint (FSD check) && tsc --noEmit
make build  # сборка бинарников api/seed и production-бандла фронта
```

## Основные API-эндпоинты (`/api/v1`)
- `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me`
- `GET /users`, `PATCH /users/:id`
- `GET/POST /companies`, `GET/PUT/DELETE /companies/:id`
- `GET/POST /contacts`, `GET/PUT/DELETE /contacts/:id`
- `GET /deals/stages`, `GET/POST /deals`, `GET/PUT/DELETE /deals/:id`, `PATCH /deals/:id/stage`
- `GET/POST /tasks`, `GET/PUT/DELETE /tasks/:id`, `PATCH /tasks/:id/status`
- `GET/POST /activities`
- `GET /analytics/dashboard`
- `GET/POST /payments`, `GET /payments/:id`, `POST /payments/:id/sync`, `POST /webhooks/yookassa`
- `POST /notifications/email`
- `GET /swagger/`, `GET /swagger/openapi.yaml` (управляется через `SWAGGER_ENABLED`)
- `GET /healthz`, `GET /readyz`

## Деплой через Ansible

Подробная инструкция - в `infrastructure/README.md`:

```bash
cd infrastructure/ansible
ansible-galaxy collection install -r requirements.yml
ansible-playbook -i inventories/production/hosts.ini playbooks/site.yml --ask-vault-pass
```
