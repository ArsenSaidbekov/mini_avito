package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mini_avito/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Бизнес-ошибки уровня сервиса (handler сопоставляет их со статусами HTTP).
var (
	ErrInvalidCredentials = errors.New("invalid login or password")
	ErrLoginTaken         = errors.New("login already taken")
	ErrInvalidLogin       = errors.New("login must be 3-64 characters")
	ErrInvalidPassword    = errors.New("password must be 6-72 characters")
)

// AuthRepositoryInterface — что сервис аутентификации ожидает от слоя данных.
type AuthRepositoryInterface interface {
	CreateUser(ctx context.Context, login, passwordHash string) (int, error)
	GetUserByLogin(ctx context.Context, login string) (repository.User, error)
}

// AuthServiceInterface — что сервис предоставляет наружу (handler знает только это).
type AuthServiceInterface interface {
	Register(ctx context.Context, login, password string) (int, error)
	Login(ctx context.Context, login, password string) (string, error)
}

type authService struct {
	repo      AuthRepositoryInterface
	jwtSecret []byte
	jwtTTL    time.Duration
}

// NewAuthService — конструктор. Принимает репозиторий, секрет JWT и время жизни токена.
func NewAuthService(repo AuthRepositoryInterface, jwtSecret string, jwtTTL time.Duration) AuthServiceInterface {
	return &authService{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
		jwtTTL:    jwtTTL,
	}
}

// Register создаёт пользователя: валидирует ввод, хэширует пароль, сохраняет в БД.
func (s *authService) Register(ctx context.Context, login, password string) (int, error) {
	if len(login) < 3 || len(login) > 64 {
		return 0, ErrInvalidLogin
	}
	// bcrypt не работает со строками длиннее 72 байт.
	if len(password) < 6 || len(password) > 72 {
		return 0, ErrInvalidPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("failed to hash password: %w", err)
	}

	id, err := s.repo.CreateUser(ctx, login, string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrLoginTaken) {
			return 0, ErrLoginTaken
		}
		return 0, err
	}

	return id, nil
}

// Login проверяет пару логин/пароль и возвращает JWT.
func (s *authService) Login(ctx context.Context, login, password string) (string, error) {
	if login == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			// Не уточняем причину — защита от перебора логинов.
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.generateJWT(user.ID, user.Login)
}

// generateJWT собирает HS256-токен с user_id и login в claims.
func (s *authService) generateJWT(userID int, login string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": userID,
		"login":   login,
		"iat":     now.Unix(),
		"exp":     now.Add(s.jwtTTL).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	return signed, nil
}
