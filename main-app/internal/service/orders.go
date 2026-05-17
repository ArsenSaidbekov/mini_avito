package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mini_avito/internal/repository"
	"mini_avito/internal/kafka"
)

// Бизнес-ошибки слоя сервиса заказов.
var (
	ErrInvalidUserID         = errors.New("user_id must be positive")
	ErrInvalidOrderID        = errors.New("order_id must be positive")
	ErrInvalidOrderTitle     = errors.New("title must be 1-255 characters")
	ErrInvalidOrderDesc      = errors.New("description must be 1-2000 characters")
	ErrInvalidOrderStatus    = errors.New("status must be one of: active, sold")
	ErrOrderUserDoesNotExist = errors.New("user does not exist")
	ErrOrderNotFound         = errors.New("order not found or access denied")
	ErrInvalidPagination     = errors.New("invalid pagination params")
)

// Константы пагинации.
const (
	DefaultFeedLimit = 20
	MaxFeedLimit     = 100
)

// OrderRepositoryInterface — что сервис заказов ожидает от слоя данных.
type OrderRepositoryInterface interface {
	CreateOrder(ctx context.Context, userID int, title, description string) (int, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]repository.Order, error)
	GetOrderByID(ctx context.Context, orderID int) (repository.Order, error)
	UpdateOrderStatus(ctx context.Context, orderID, userID int, status string) error
	GetFeedExcludingUser(ctx context.Context, excludeUserID, limit, offset int) ([]repository.OrderWithAuthor, error)
}

// UserRepositoryInterface — интерфейс для получения данных пользователя.
type UserRepositoryInterface interface {
	GetUserByID(ctx context.Context, userID int) (repository.User, error)
}

// OrderServiceInterface — что сервис предоставляет наружу.
type OrderServiceInterface interface {
	CreateOrder(ctx context.Context, userID int, title, description string) (int, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]repository.Order, error)
	GetOrderByID(ctx context.Context, userID, orderID int) (repository.Order, error)
	UpdateOrderStatus(ctx context.Context, userID, orderID int, status string) error
	GetFeed(ctx context.Context, userID, limit, offset int) ([]repository.OrderWithAuthor, error)
}

type orderService struct {
	repo      OrderRepositoryInterface
	userRepo  UserRepositoryInterface
	kafkaProd *kafka.Producer
}

func NewOrderService(repo OrderRepositoryInterface, userRepo UserRepositoryInterface, kafkaProd *kafka.Producer) OrderServiceInterface {
	return &orderService{
		repo:      repo,
		userRepo:  userRepo,
		kafkaProd: kafkaProd,
	}
}

// CreateOrder валидирует входные данные и создаёт новое объявление.
func (s *orderService) CreateOrder(ctx context.Context, userID int, title, description string) (int, error) {
	if userID <= 0 {
		return 0, ErrInvalidUserID
	}
	if l := len(title); l < 1 || l > 255 {
		return 0, ErrInvalidOrderTitle
	}
	if l := len(description); l < 1 || l > 2000 {
		return 0, ErrInvalidOrderDesc
	}

	id, err := s.repo.CreateOrder(ctx, userID, title, description)
	if err != nil {
		if errors.Is(err, repository.ErrOrderUserNotFound) {
			return 0, ErrOrderUserDoesNotExist
		}
		return 0, fmt.Errorf("failed to create order: %w", err)
	}

	if s.kafkaProd != nil {
		go func() {
			eventCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			user, err := s.userRepo.GetUserByID(eventCtx, userID)
			if err != nil {
				fmt.Printf("warning: failed to get user data for order creation event: %v\n", err)
				return
			}

			event := &kafka.OrderCreatedEvent{
				UserID:      int64(userID),
				OrderID:     int64(id),
				Title:       title,
				Description: description,
				Email:       user.Email,
				FirstName:   user.FirstName,
				LastName:    user.LastName,
			}

			if err := s.kafkaProd.PublishOrderCreated(eventCtx, event); err != nil {
				fmt.Printf("warning: failed to publish order creation event to Kafka: %v\n", err)
			}
		}()
	}

	return id, nil
}

// GetOrdersByUserID возвращает список объявлений пользователя.
func (s *orderService) GetOrdersByUserID(ctx context.Context, userID int) ([]repository.Order, error) {
	if userID <= 0 {
		return nil, ErrInvalidUserID
	}
	return s.repo.GetOrdersByUserID(ctx, userID)
}

// GetOrderByID возвращает одно объявление, но только если оно принадлежит userID.
func (s *orderService) GetOrderByID(ctx context.Context, userID, orderID int) (repository.Order, error) {
	if userID <= 0 {
		return repository.Order{}, ErrInvalidUserID
	}
	if orderID <= 0 {
		return repository.Order{}, ErrInvalidOrderID
	}

	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return repository.Order{}, ErrOrderNotFound
		}
		return repository.Order{}, fmt.Errorf("failed to get order: %w", err)
	}

	if order.UserID != userID {
		return repository.Order{}, ErrOrderNotFound
	}

	return order, nil
}

// UpdateOrderStatus меняет статус объявления.
func (s *orderService) UpdateOrderStatus(ctx context.Context, userID, orderID int, status string) error {
	if userID <= 0 {
		return ErrInvalidUserID
	}
	if orderID <= 0 {
		return ErrInvalidOrderID
	}
	if _, ok := repository.AllowedOrderStatuses[status]; !ok {
		return ErrInvalidOrderStatus
	}

	err := s.repo.UpdateOrderStatus(ctx, orderID, userID, status)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return ErrOrderNotFound
		}
		return fmt.Errorf("failed to update order status: %w", err)
	}
	return nil
}

// GetFeed возвращает ленту активных объявлений всех пользователей, кроме текущего.
// Валидирует и нормализует limit/offset:
//   - limit <= 0 → DefaultFeedLimit (20)
//   - limit > MaxFeedLimit → MaxFeedLimit (100)
//   - offset < 0 → 0
func (s *orderService) GetFeed(ctx context.Context, userID, limit, offset int) ([]repository.OrderWithAuthor, error) {
	if userID <= 0 {
		return nil, ErrInvalidUserID
	}

	if limit <= 0 {
		limit = DefaultFeedLimit
	}
	if limit > MaxFeedLimit {
		limit = MaxFeedLimit
	}
	if offset < 0 {
		offset = 0
	}

	return s.repo.GetFeedExcludingUser(ctx, userID, limit, offset)
}
