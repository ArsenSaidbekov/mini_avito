# Mini Avito

Сервис размещения объявлений на архитектуре микросервисов с использованием Go, PostgreSQL и Kafka.

## Функциональность

- Регистрация и авторизация пользователей с использованием JWT
- CRUD операции для объявлений
- Управление статусом объявлений (активно, продано)
- Просмотр ленты активных объявлений с пагинацией
- Асинхронная отправка уведомлений по электронной почте через Kafka
- Мониторинг и метрики приложений в Prometheus и Grafana

## Архитектура

```
┌─────────────────────┐
│  Браузер :3001      │
└──────────┬──────────┘
           │
┌──────────▼──────────┐         ┌─────────────────────┐
│  frontend (nginx)   │         │  notification-svc   │
│  React SPA          │         │  Go :8081           │
└──────────┬──────────┘         │  - читает Kafka     │
           │ /api/*             │  - шлёт письма SMTP │
           │                    └──────────▲──────────┘
┌──────────▼──────────┐                    │
│  main-app (server)  │   Kafka            │
│  Go :8080           ├────────────────────┘
│  - REST API         │   topic:
│  - JWT auth         │   user-events
│  - PostgreSQL       │
└──────────┬──────────┘
           │
┌──────────▼──────────┐         ┌─────────────────────┐
│  PostgreSQL :5433   │         │  MailHog :8025      │
│  таблицы users,     │         │  тестовый SMTP-UI   │
│  orders             │         └─────────────────────┘
└─────────────────────┘

   Prometheus :9090 ◄─── метрики из main-app, notification-svc
   Grafana :3000    ◄─── визуализация
```

### Компоненты системы

- **main-app** — основной REST API с бизнес-логикой (регистрация, объявления, лента)
- **notification-service** — обработчик событий из Kafka с отправкой уведомлений по email
- **frontend** — веб-интерфейс на React (TypeScript + Tailwind CSS)

### Инфраструктура

- **PostgreSQL** — база данных (пользователи и объявления)
- **Kafka + Zookeeper** — асинхронная обработка событий между сервисами
- **MailHog** — тестовый SMTP-сервер для разработки
- **Prometheus** — сбор метрик приложений
- **Grafana** — визуализация метрик и мониторинг

## Установка и запуск

### Требования

- Docker и Docker Compose
- 4+ ГБ оперативной памяти
- Свободные порты: 3000, 3001, 5433, 8025, 8080, 8081, 9090, 9092, 2181

### Инструкции

1. Клонируйте репозиторий:
   ```bash
   git clone <repository-url>
   cd mini_avito
   ```

2. Создайте конфигурационные файлы `.env` на основе примеров:
   - `.env` в корне проекта
   - `main-app/.env`
   - `notification-service/.env`
   
   Убедитесь, что значения `JWT_SECRET` и `DB_PASSWORD` совпадают во всех файлах.

3. Запустите приложение:
   ```bash
   docker compose up --build -d
   ```

4. Проверьте статус контейнеров:
   ```bash
   docker compose ps
   ```

5. Откройте приложение: http://localhost:3001

### Доступные интерфейсы

- **Веб-приложение**: http://localhost:3001
- **MailHog (тестовые письма)**: http://localhost:8025
- **Grafana (метрики)**: http://localhost:3000
- **Prometheus**: http://localhost:9090

## Разработка

### Остановка приложения

```bash
docker compose down
```

### Структура проекта

```
.
├── main-app/           # Основной API сервис (Go)
├── notification-service/   # Сервис уведомлений (Go)
├── frontend/           # Веб-интерфейс (React + TypeScript)
├── grafana/            # Конфигурация Grafana
├── prometheus/         # Конфигурация Prometheus
└── docker-compose.yaml # Конфигурация Docker Compose
```

### Просмотр логов

Для просмотра логов конкретного сервиса:

```bash
docker compose logs -f main-app
docker compose logs -f notification-service
docker compose logs -f frontend
```

## Технологический стек

- **Backend**: Go 1.21+
- **Frontend**: React 18, TypeScript, Tailwind CSS, Vite
- **База данных**: PostgreSQL 15
- **Брокер сообщений**: Apache Kafka
- **Мониторинг**: Prometheus, Grafana



