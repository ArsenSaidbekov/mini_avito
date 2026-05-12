package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"mini_avito/internal/kafka"
	// "mini_avito/internal/models"
	"mini_avito/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Бизнес-ошибки уровня сервиса (handler сопоставляет их со статусами HTTP).
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already taken")
	ErrInvalidEmail       = errors.New("email must be 5-128 characters and contain @")
	ErrInvalidFirstName   = errors.New("first name must be 1-64 characters")
	ErrInvalidLastName    = errors.New("last name must be 1-64 characters")
	ErrInvalidPassword    = errors.New("password must be 6-72 characters")
)

// AuthRepositoryInterface — что сервис аутентификации ожидает от слоя данных.
type AuthRepositoryInterface interface {
	CreateUser(ctx context.Context, email, firstName, lastName, passwordHash string) (int, error)
	GetUserByEmail(ctx context.Context, email string) (repository.User, error)
}

// AuthServiceInterface — что сервис предоставляет наружу (handler знает только это).
type AuthServiceInterface interface {
	Register(ctx context.Context, email, firstName, lastName, password string) (int, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type authService struct {
	repo      AuthRepositoryInterface
	jwtSecret []byte
	jwtTTL    time.Duration
	kafkaProd *kafka.Producer
}

// NewAuthService — конструктор. Принимает репозиторий, секрет JWT, время жизни токена и Kafka producer.
func NewAuthService(repo AuthRepositoryInterface, jwtSecret string, jwtTTL time.Duration, kafkaProd *kafka.Producer) AuthServiceInterface {
	return &authService{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
		jwtTTL:    jwtTTL,
		kafkaProd: kafkaProd,
	}
}

func validateEmail(email string) bool {
	if len(email) < 5 || len(email) > 128 {
		return false
	}
	if !strings.Contains(email, "@") {
		return false
	}
	return true
}

func validateName(value string) bool {
	trimmed := strings.TrimSpace(value)
	return len(trimmed) >= 1 && len(trimmed) <= 64
}

// Register создаёт пользователя: валидирует ввод, хэширует пароль, сохраняет в БД и публикует событие в Kafka.
func (s *authService) Register(ctx context.Context, email, firstName, lastName, password string) (int, error) {
	if !validateEmail(email) {
		return 0, ErrInvalidEmail
	}
	if !validateName(firstName) {
		return 0, ErrInvalidFirstName
	}
	if !validateName(lastName) {
		return 0, ErrInvalidLastName
	}
	if len(password) < 6 || len(password) > 72 {
		return 0, ErrInvalidPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("failed to hash password: %w", err)
	}

	id, err := s.repo.CreateUser(ctx, email, firstName, lastName, string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			return 0, ErrEmailTaken
		}
		return 0, err
	}

	// Публикуем событие в Kafka асинхронно
	if s.kafkaProd != nil {
		go func() {
			eventCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			event := &kafka.UserRegisteredEvent{
				UserID:       int64(id),
				Email:        email,
				FirstName:    firstName,
				LastName:     lastName,
				RegisteredAt: time.Now(),
			}

			if err := s.kafkaProd.PublishUserRegistered(eventCtx, event); err != nil {
				fmt.Printf("warning: failed to publish registration event to Kafka: %v\n", err)
			}
		}()
	}

	return id, nil
}

// Login проверяет email/пароль и возвращает JWT.
func (s *authService) Login(ctx context.Context, email, password string) (string, error) {
	if email == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.generateJWT(user.ID, user.Email, user.FirstName, user.LastName)
}

// generateJWT собирает HS256-токен с user_id и email в claims.
func (s *authService) generateJWT(userID int, email, firstName, lastName string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":    userID,
		"email":      email,
		"first_name": firstName,
		"last_name":  lastName,
		"iat":        now.Unix(),
		"exp":        now.Add(s.jwtTTL).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	return signed, nil
}
