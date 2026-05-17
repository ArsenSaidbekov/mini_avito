package kafka

import (
    "context"
    "encoding/json"
    "log"
    "time"

    "github.com/segmentio/kafka-go"
    "notification_service/internal/service"
)

type UserRegisteredEvent struct {
    EventID     string    `json:"event_id"`
    EventType   string    `json:"event_type"`
    Timestamp   time.Time `json:"timestamp"`
    UserID      int64     `json:"user_id"`
    Email       string    `json:"email"`
    FirstName   string    `json:"first_name"`
    LastName    string    `json:"last_name"`
    RegisteredAt time.Time `json:"registered_at"`
}

type OrderCreatedEvent struct {
    EventID     string    `json:"event_id"`
    EventType   string    `json:"event_type"`
    Timestamp   time.Time `json:"timestamp"`
    UserID      int64     `json:"user_id"`
    Email       string    `json:"email"`
    FirstName   string    `json:"first_name"`
    LastName    string    `json:"last_name"`
    OrderID     int64     `json:"order_id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
}

type Consumer struct {
    reader       *kafka.Reader
    notificationService service.NotificationServiceInterface
}

func NewConsumer(brokers []string, topic, groupID string, notificationService service.NotificationServiceInterface) *Consumer {
    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers:        brokers,
        Topic:          topic,
        GroupID:        groupID,
        MinBytes:       10e3,
        MaxBytes:       10e6,
        MaxWait:        1 * time.Second,
        CommitInterval: 1 * time.Second,
        StartOffset:    kafka.LastOffset,
    })
    
    return &Consumer{
        reader:              reader,
        notificationService: notificationService,
    }
}

func (c *Consumer) Start(ctx context.Context) error {
    log.Println("Starting Kafka consumer...")
    
    for {
        select {
        case <-ctx.Done():
            log.Println("Stopping Kafka consumer...")
            return c.reader.Close()
        default:
            msg, err := c.reader.ReadMessage(ctx)
            if err != nil {
                log.Printf("Error reading message: %v", err)
                continue
            }
            
            // Определяем тип события по header
            var eventType string
            for _, header := range msg.Headers {
                if header.Key == "event_type" {
                    eventType = string(header.Value)
                    break
                }
            }
            
            switch eventType {
            case "user.registered":
                if err := c.handleUserRegistered(msg.Value); err != nil {
                    log.Printf("Failed to handle user.registered: %v", err)
                    continue
                }
            case "order.created":
                if err := c.handleOrderCreated(msg.Value); err != nil {
                    log.Printf("Failed to handle order.created: %v", err)
                    continue
                }
            default:
                log.Printf("Unknown event type: %s", eventType)
            }
            
            if err := c.reader.CommitMessages(ctx, msg); err != nil {
                log.Printf("Failed to commit message: %v", err)
            }
        }
    }
}

func (c *Consumer) handleUserRegistered(data []byte) error {
    var event UserRegisteredEvent
    if err := json.Unmarshal(data, &event); err != nil {
        return err
    }
    
    log.Printf("Processing user.registered event: user_id=%d, email=%s", event.UserID, event.Email)
    
    // Отправляем приветственное письмо
    err := c.notificationService.SendRegistrationEmail(
        context.Background(),
        event.Email,
        event.FirstName,
        event.LastName,
    )
    
    if err != nil {
        log.Printf("Failed to send welcome email to %s: %v", event.Email, err)
        return err
    }
    
    log.Printf("Welcome email sent successfully to %s", event.Email)
    return nil
}

func (c *Consumer) handleOrderCreated(data []byte) error {
    var event OrderCreatedEvent
    if err := json.Unmarshal(data, &event); err != nil {
        return err
    }

    err := c.notificationService.SendOrderCreationEmail(
        context.Background(),
        event.Email,
        event.FirstName,
        event.LastName,
        event.Title,
    )

    if err != nil {
        log.Printf("Failed to send order creation email to %s: %v", event.UserID, err)
        return err
    }
    
    log.Printf("Order creation email sent successfully to %s", event.UserID)
    return nil
}