package service

import (
    "context"
    "errors"
    "fmt"
    "strings"

    "notification_service/internal/repository"
)

var (
    ErrInvalidEmail     = errors.New("invalid email")
    ErrInvalidFirstName = errors.New("invalid first name")
    ErrInvalidLastName  = errors.New("invalid last name")
)

type NotificationServiceInterface interface {
    SendRegistrationEmail(ctx context.Context, email, firstName, lastName string) error
    SendOrderCreationEmail(ctx context.Context, email, firstName, lastName, title string) error
}

type notificationService struct {
    sender repository.EmailSenderInterface
}

func NewNotificationService(sender repository.EmailSenderInterface) NotificationServiceInterface {
    return &notificationService{sender: sender}
}

func validateEmail(email string) bool {
    email = strings.TrimSpace(email)
    return len(email) >= 5 && len(email) <= 128 && strings.Contains(email, "@")
}

func validateName(value string) bool {
    trimmed := strings.TrimSpace(value)
    return len(trimmed) >= 1 && len(trimmed) <= 64
}

func (s *notificationService) SendRegistrationEmail(ctx context.Context, email, firstName, lastName string) error {
    if !validateEmail(email) {
        return ErrInvalidEmail
    }
    if !validateName(firstName) {
        return ErrInvalidFirstName
    }
    if !validateName(lastName) {
        return ErrInvalidLastName
    }

    subject := fmt.Sprintf("Добро пожаловать, %s!", firstName)
    body := fmt.Sprintf(
        "Здравствуйте, %s %s!\n\nСпасибо за регистрацию. Ваш аккаунт готов к использованию.",
        firstName,
        lastName,
    )

    return s.sender.SendEmail(email, subject, body)
}

func (s *notificationService) SendOrderCreationEmail(ctx context.Context, email, firstName, lastName, title string) error {
    if !validateEmail(email) {
        return ErrInvalidEmail
    }
    if !validateName(firstName) {
        return ErrInvalidFirstName
    }
    if !validateName(lastName) {
        return ErrInvalidLastName
    }

    subject := fmt.Sprintf("Объявление создано!")
    body := fmt.Sprintf(
        "Здравствуйте, %s %s!\n\nВаше новое объявление \"%s\" успешно создано!",
        firstName,
        lastName,
        title,
    )

    return s.sender.SendEmail(email, subject, body)
}
