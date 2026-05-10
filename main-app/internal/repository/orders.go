package repository

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Возможные статусы заказа.
const (
	OrderStatusActive = "active"
	OrderStatusSold   = "sold"
)

// Order — модель объявления (заказа) в слое данных.
type Order struct {
	ID          int
	UserID      int
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
}

// ErrOrderUserNotFound — пользователь, на которого создаётся заказ, не существует.
var ErrOrderUserNotFound = errors.New("order's user not found")

// CreateOrder сохраняет новое объявление и возвращает его id.
// Если user_id не существует — возвращает ErrOrderUserNotFound (FK violation, код 23503).
func (r *PostgresRepository) CreateOrder(ctx context.Context, userID int, title, description string) (int, error) {
	query := `
		INSERT INTO orders (user_id, title, description, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var id int
	err := r.db.QueryRowContext(ctx, query, userID, title, description, OrderStatusActive).Scan(&id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return 0, ErrOrderUserNotFound
		}
		return 0, fmt.Errorf("failed to insert order: %w", err)
	}

	return id, nil
}

// GetOrdersByUserID возвращает все объявления пользователя, отсортированные по дате (новые сверху).
// Если у пользователя нет заказов — возвращает пустой срез без ошибки.
func (r *PostgresRepository) GetOrdersByUserID(ctx context.Context, userID int) ([]Order, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Title, &o.Description, &o.Status, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan order row: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return orders, nil
}

// isForeignKeyViolation определяет нарушение FOREIGN KEY (код 23503) от lib/pq.
func isForeignKeyViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "23503") || contains(msg, "violates foreign key constraint")
}
