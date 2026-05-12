package models

import "time"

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
