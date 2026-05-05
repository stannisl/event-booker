# EventBooker

Учебный сервис бронирования мероприятий на Go: создание событий, бронирование мест, подтверждение брони и автоматическая отмена неоплаченных броней по дедлайну.

## Стек

- Go, Gin
- PostgreSQL, pgxpool
- `errgroup` для совместного запуска HTTP-сервера и фонового scheduler-а
- транзакции PostgreSQL с `SERIALIZABLE`, `FOR UPDATE` и `FOR UPDATE SKIP LOCKED`

## Запуск

1. Поднять PostgreSQL:

```bash
docker compose up -d postgres
```

2. Применить миграцию:

```bash
psql "postgres://event_booker:event_booker@localhost:5432/event_booker?sslmode=disable" -f migrations/001_init.up.sql
```

3. Создать `.env` из примера и запустить сервис:

```bash
cp .env.example .env
go run ./cmd/event-booker
```

4. Открыть страницы:

- пользовательская: http://localhost:8080/
- администраторская: http://localhost:8080/admin
- Adminer: http://localhost:8081/

## API

### Создать мероприятие

```http
POST /events
Content-Type: application/json

{
  "title": "Go workshop",
  "starts_at": "2026-05-10T12:00:00Z",
  "capacity": 20,
  "booking_ttl_minutes": 15
}
```

### Забронировать место

```http
POST /events/{id}/book
Content-Type: application/json

{
  "user_name": "Ivan",
  "user_email": "ivan@example.com"
}
```

### Подтвердить бронь

```http
POST /events/{id}/confirm
Content-Type: application/json

{
  "booking_id": 1,
  "user_email": "ivan@example.com"
}
```

### Получить мероприятие

```http
GET /events/{id}
```

Также есть `GET /events` для списка мероприятий, который использует веб-интерфейс.

## Поведение бронирования

- Pending и confirmed брони занимают места.
- Если мест нет, новая бронь не создается.
- Для одного email разрешена только одна активная бронь на мероприятие.
- Scheduler периодически отменяет pending-брони, у которых истек `expires_at`.
- TTL можно задавать отдельно для мероприятия через `booking_ttl_minutes`; если не задан, используется `BOOKING_DEFAULT_TTL`.
