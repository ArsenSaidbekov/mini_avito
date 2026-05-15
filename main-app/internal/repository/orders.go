package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Возможные статусы заказа.
const (
	OrderStatusActive = "active"
	OrderStatusSold   = "sold"
)

// AllowedOrderStatuses — статусы, которые валидны при обновлении.
var AllowedOrderStatuses = map[string]struct{}{
	OrderStatusActive: {},
	OrderStatusSold:   {},
}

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

// ErrOrderNotFound — объявление не найдено (или не принадлежит этому пользователю).
var ErrOrderNotFound = errors.New("order not found")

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

// GetOrderByID возвращает объявление по его ID.
// Если объявления нет — ErrOrderNotFound.
func (r *PostgresRepository) GetOrderByID(ctx context.Context, orderID int) (Order, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at
		FROM orders
		WHERE id = $1
	`

	var o Order
	err := r.db.QueryRowContext(ctx, query, orderID).Scan(
		&o.ID, &o.UserID, &o.Title, &o.Description, &o.Status, &o.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, ErrOrderNotFound
		}
		return Order{}, fmt.Errorf("failed to query order: %w", err)
	}

	return o, nil
}

// UpdateOrderStatus обновляет статус объявления, принадлежащего конкретному пользователю.
// Условие `WHERE id = $2 AND user_id = $3` гарантирует, что чужое объявление поменять нельзя.
// Если строка не найдена (нет такого id или владелец другой) — возвращает ErrOrderNotFound.
func (r *PostgresRepository) UpdateOrderStatus(ctx context.Context, orderID, userID int, status string) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2 AND user_id = $3
	`

	result, err := r.db.ExecContext(ctx, query, status, orderID, userID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrOrderNotFound
	}

	return nil
}

// isForeignKeyViolation определяет нарушение FOREIGN KEY (код 23503) от lib/pq.
func isForeignKeyViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "23503") || contains(msg, "violates foreign key constraint")
}
