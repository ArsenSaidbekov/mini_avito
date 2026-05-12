# Kafka интеграция

## Архитектура

### Основной сервис (main-app)
- Публикует события в Kafka топик `user-events` при регистрации пользователя
- Использует Kafka producer для отправки событий асинхронно
- Типы событий: `user.registered`, `order.created`

### Сервис уведомлений (notification-service)
- Слушает события из Kafka топика (будет реализовано в Consumer)
- При получении события `user.registered` отправляет письмо на email

## Переменные окружения

### Для основного сервиса (main-app)
```bash
KAFKA_BROKERS=localhost:9092      # Адреса Kafka брокеров (через запятую)
KAFKA_TOPIC=user-events            # Топик для публикации событий
```

### Для сервиса уведомлений (notification-service)
```bash
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=user-events
KAFKA_GROUP_ID=notification-service
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=your-email@example.com
SMTP_PASSWORD=your-password
EMAIL_FROM=no-reply@example.com
```

## Структура событий

### UserRegisteredEvent
```json
{
  "event_id": "uuid",
  "event_type": "user.registered",
  "timestamp": "2026-05-10T12:00:00Z",
  "user_id": 123,
  "email": "user@example.com",
  "first_name": "Ivan",
  "last_name": "Petrov",
  "registered_at": "2026-05-10T12:00:00Z"
}
```

### OrderCreatedEvent
```json
{
  "event_id": "uuid",
  "event_type": "order.created",
  "timestamp": "2026-05-10T12:00:00Z",
  "user_id": 123,
  "order_id": 456,
  "title": "Продам велосипед",
  "description": "В хорошем состоянии"
}
```

## Запуск Kafka локально (Docker)

```yaml
version: '3.8'
services:
  zookeeper:
    image: confluentinc/cp-zookeeper:7.5.0
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
    ports:
      - "2181:2181"

  kafka:
    image: confluentinc/cp-kafka:7.5.0
    depends_on:
      - zookeeper
    ports:
      - "9092:9092"
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://kafka:29092,PLAINTEXT_HOST://localhost:9092
      KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: PLAINTEXT:PLAINTEXT,PLAINTEXT_HOST:PLAINTEXT
      KAFKA_INTER_BROKER_LISTENER_NAME: PLAINTEXT
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
```

## Изменения в коде

### main-app/cmd/main.go
- Инициализирует Kafka producer
- Передает producer в AuthService

### main-app/internal/service/auth.go
- Register() публикует UserRegisteredEvent при успешной регистрации
- Публикация происходит асинхронно (в отдельной горутине)

### main-app/internal/kafka/producer.go
- PublishUserRegistered() - публикует событие регистрации
- PublishOrderCreated() - публикует событие создания заказа
- Автоматическое заполнение метаданных (event_id, timestamp)
- Retry логика (до 3 попыток)

### main-app/go.mod
- Добавлена зависимость github.com/segmentio/kafka-go
- Добавлена зависимость github.com/google/uuid для генерации event_id

## Мониторинг и отладка

### Проверить, существует ли топик
```bash
docker exec -it kafka kafka-topics --bootstrap-server localhost:9092 --list
```

### Создать топик (если не существует)
```bash
docker exec -it kafka kafka-topics --bootstrap-server localhost:9092 \
  --create --topic user-events --partitions 3 --replication-factor 1
```

### Слушать сообщения в топике
```bash
docker exec -it kafka kafka-console-consumer --bootstrap-server localhost:9092 \
  --topic user-events --from-beginning
```

## Производительность и надежность

- **Batching**: Сообщения группируются (размер батча 100, timeout 100ms)
- **Compression**: Используется Snappy для сжатия
- **Reliability**: RequiredAcks установлен на RequireAll (подтверждение от всех реплик)
- **Async Publishing**: События публикуются асинхронно, не блокируя регистрацию
- **Retry Logic**: Встроенная логика повтора при ошибках
