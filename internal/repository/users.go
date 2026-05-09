package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// User — модель пользователя в слое данных.
type User struct {
	ID           int
	Login        string
	PasswordHash string
}

// ErrUserNotFound — возвращается, когда пользователя с таким логином нет.
var ErrUserNotFound = errors.New("user not found")

// ErrLoginTaken — возвращается, когда логин уже занят.
var ErrLoginTaken = errors.New("login already taken")

// CreateUser сохраняет нового пользователя и возвращает его id.
// Если логин занят — возвращает ErrLoginTaken.
func (r *PostgresRepository) CreateUser(ctx context.Context, login, passwordHash string) (int, error) {
	query := `INSERT INTO users (login, password_hash) VALUES ($1, $2) RETURNING id`

	var id int
	err := r.db.QueryRowContext(ctx, query, login, passwordHash).Scan(&id)
	if err != nil {
		// 23505 — unique_violation в PostgreSQL.
		if isUniqueViolation(err) {
			return 0, ErrLoginTaken
		}
		return 0, fmt.Errorf("failed to insert user: %w", err)
	}

	return id, nil
}

// GetUserByLogin ищет пользователя по логину.
// Если пользователя нет — возвращает ErrUserNotFound.
func (r *PostgresRepository) GetUserByLogin(ctx context.Context, login string) (User, error) {
	query := `SELECT id, login, password_hash FROM users WHERE login = $1`

	var u User
	err := r.db.QueryRowContext(ctx, query, login).Scan(&u.ID, &u.Login, &u.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("failed to query user: %w", err)
	}

	return u, nil
}

// isUniqueViolation определяет нарушение UNIQUE-ограничения PostgreSQL
// без жёсткой зависимости на пакет драйвера в этом файле.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	// Сообщение от lib/pq содержит код 23505 при нарушении уникальности.
	msg := err.Error()
	return contains(msg, "23505") || contains(msg, "duplicate key value")
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
