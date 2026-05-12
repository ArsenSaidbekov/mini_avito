# Notification Service

Микросервис отправляет email-уведомления клиентам. Пока реализован один тип уведомления: письмо после регистрации.

## Запуск

Установите переменные окружения:

- `SMTP_HOST` - адрес SMTP-сервера
- `SMTP_PORT` - порт SMTP (по умолчанию `587`)
- `SMTP_USERNAME` - имя пользователя SMTP (опционально)
- `SMTP_PASSWORD` - пароль SMTP (опционально)
- `EMAIL_FROM` - адрес отправителя
- `HTTP_PORT` - порт сервиса (по умолчанию `8081`)

Запустить:

```bash
cd notification-service
go run ./cmd
```

## API

### POST /notify/registration

Тело запроса:

```json
{
  "email": "user@example.com",
  "first_name": "Ivan",
  "last_name": "Petrov"
}
```

Ответ при успехе:

```json
{ "status": "ok" }
```

Если данные некорректны, возвращается `400 Bad Request`.
