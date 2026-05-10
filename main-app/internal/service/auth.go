package service

import (
	"context"
	"errors"
	"fmt"
    "strings"
    "time"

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
}

// NewAuthService — конструктор. Принимает репозиторий, секрет JWT и время жизни токена.
func NewAuthService(repo AuthRepositoryInterface, jwtSecret string, jwtTTL time.Duration) AuthServiceInterface {
    return &authService{
        repo:      repo,
        jwtSecret: []byte(jwtSecret),
        jwtTTL:    jwtTTL,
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

// Register создаёт пользователя: валидирует ввод, хэширует пароль, сохраняет в БД.
func (s *authService) Register(ctx context.Context, email, firstName, lastName, password string) (int, error) {
    if !validateEmail(email) {
        return 0, ErrInvalidEmail
    }
    if len(firstName) < 1 || len(firstName) > 64 {
        return 0, ErrInvalidFirstName
    }
    if len(lastName) < 1 || len(lastName) > 64 {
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
	return signed, nil
}
