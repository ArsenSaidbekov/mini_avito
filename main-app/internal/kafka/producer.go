package kafka

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "time"

    "github.com/google/uuid"
    "github.com/segmentio/kafka-go"
)

// Константы событий
const (
    UserRegistered = "user.registered"
    OrderCreated   = "order.created"
)

// UserRegisteredEvent событие регистрации пользователя
type UserRegisteredEvent struct {
    EventID      string    `json:"event_id"`
    EventType    string    `json:"event_type"`
    Timestamp    time.Time `json:"timestamp"`
    UserID       int64     `json:"user_id"`
    Email        string    `json:"email"`
    FirstName    string    `json:"first_name"`
    LastName     string    `json:"last_name"`
    RegisteredAt time.Time `json:"registered_at"`
}

// OrderCreatedEvent событие создания объявления
type OrderCreatedEvent struct {
    EventID     string    `json:"event_id"`
    EventType   string    `json:"event_type"`
    Timestamp   time.Time `json:"timestamp"`
    UserID      int64     `json:"user_id"`
    OrderID     int64     `json:"order_id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
}

// Producer Kafka producer
type Producer struct {
    writer *kafka.Writer
    topic  string
}

// NewProducer создает новый Kafka producer
func NewProducer(brokers []string, topic string) (*Producer, error) {
    if len(brokers) == 0 {
        return nil, fmt.Errorf("kafka brokers list is empty")
    }
    
    writer := &kafka.Writer{
        Addr:         kafka.TCP(brokers...),
        Topic:        topic,
        Balancer:     &kafka.LeastBytes{},
        RequiredAcks: kafka.RequireAll,  // Ждем подтверждения от всех реплик
        MaxAttempts:  3,                  // Максимум попыток
        BatchSize:    100,                // Размер батча
        BatchTimeout: 100 * time.Millisecond,
        Compression:  kafka.Snappy,       // Сжимаем сообщения
    }
    
    return &Producer{
        writer: writer,
        topic:  topic,
    }, nil
}

// PublishUserRegistered публикует событие о регистрации пользователя
func (p *Producer) PublishUserRegistered(ctx context.Context, event *UserRegisteredEvent) error {
    if event == nil {
        return fmt.Errorf("event is nil")
    }
    
    // Заполняем метаданные
    event.EventID = uuid.New().String()
    event.EventType = UserRegistered
    event.Timestamp = time.Now()
    if event.RegisteredAt.IsZero() {
        event.RegisteredAt = event.Timestamp
    }
    
    eventJSON, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    message := kafka.Message{
        Key:   []byte(fmt.Sprintf("%d", event.UserID)), // Ключ для партиционирования
        Value: eventJSON,
        Time:  time.Now(),
        Headers: []kafka.Header{
            {
                Key:   "event_type",
                Value: []byte(UserRegistered),
            },
            {
                Key:   "version",
                Value: []byte("1.0"),
            },
        },
    }
    
    // Пишем в Kafka с ретарри
    for attempt := 0; attempt < 3; attempt++ {
        if err := p.writer.WriteMessages(ctx, message); err != nil {
            if attempt == 2 {
                return fmt.Errorf("failed to write message after 3 attempts: %w", err)
            }
            log.Printf("Retry %d: failed to write message: %v", attempt+1, err)
            time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
            continue
        }
        break
    }
    
    log.Printf("Published event: %s for user %d (email: %s)", 
        UserRegistered, event.UserID, event.Email)
    return nil
}

// PublishOrderCreated публикует событие о создании объявления
func (p *Producer) PublishOrderCreated(ctx context.Context, event *OrderCreatedEvent) error {
    if event == nil {
        return fmt.Errorf("event is nil")
    }
    
    event.EventID = uuid.New().String()
    event.EventType = OrderCreated
    event.Timestamp = time.Now()
    
    eventJSON, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }
    
    message := kafka.Message{
        Key:   []byte(fmt.Sprintf("%d", event.UserID)),
        Value: eventJSON,
        Time:  time.Now(),
        Headers: []kafka.Header{
            {
                Key:   "event_type",
                Value: []byte(OrderCreated),
            },
            {
                Key:   "version",
                Value: []byte("1.0"),
            },
        },
    }
    
    if err := p.writer.WriteMessages(ctx, message); err != nil {
        return fmt.Errorf("failed to write message: %w", err)
    }
    
    log.Printf("Published event: %s for order %d (user: %d)", 
        OrderCreated, event.OrderID, event.UserID)
    return nil
}

// Close закрывает Kafka producer
func (p *Producer) Close() error {
    if p.writer != nil {
        return p.writer.Close()
    }
    return nil
}