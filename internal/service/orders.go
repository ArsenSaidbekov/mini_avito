package service

import (
	"context"
	"errors"
	"fmt"

	"mini_avito/internal/repository"
)

// Бизнес-ошибки слоя сервиса заказов.
var (
	ErrInvalidUserID         = errors.New("user_id must be positive")
	ErrInvalidOrderTitle     = errors.New("title must be 1-255 characters")
	ErrInvalidOrderDesc      = errors.New("description must be 1-2000 characters")
	ErrOrderUserDoesNotExist = errors.New("user does not exist")
)

// OrderRepositoryInterface — что сервис заказов ожидает от слоя данных.
type OrderRepositoryInterface interface {
	CreateOrder(ctx context.Context, userID int, title, description string) (int, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]repository.Order, error)
}

// OrderServiceInterface — что сервис предоставляет наружу.
type OrderServiceInterface interface {
	CreateOrder(ctx context.Context, userID int, title, description string) (int, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]repository.Order, error)
}

type orderService struct {
	repo OrderRepositoryInterface
}

func NewOrderService(repo OrderRepositoryInterface) OrderServiceInterface {
	return &orderService{repo: repo}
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

	return id, nil
}

// GetOrdersByUserID возвращает список объявлений пользователя.
func (s *orderService) GetOrdersByUserID(ctx context.Context, userID int) ([]repository.Order, error) {
	if userID <= 0 {
		return nil, ErrInvalidUserID
	}
	return s.repo.GetOrdersByUserID(ctx, userID)
}
