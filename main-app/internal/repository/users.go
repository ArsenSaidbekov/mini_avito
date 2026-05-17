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
    Email        string
    FirstName    string
    LastName     string
    PasswordHash string
}

// ErrUserNotFound — возвращается, когда пользователя с таким email нет.
var ErrUserNotFound = errors.New("user not found")

// ErrEmailTaken — возвращается, когда email уже занят.
var ErrEmailTaken = errors.New("email already taken")

// CreateUser сохраняет нового пользователя и возвращает его id.
// Если email занят — возвращает ErrEmailTaken.
func (r *PostgresRepository) CreateUser(ctx context.Context, email, firstName, lastName, passwordHash string) (int, error) {
    query := `INSERT INTO users (email, first_name, last_name, password_hash) VALUES ($1, $2, $3, $4) RETURNING id`

    var id int
    err := r.db.QueryRowContext(ctx, query, email, firstName, lastName, passwordHash).Scan(&id)
    if err != nil {
        // 23505 — unique_violation в PostgreSQL.
        if isUniqueViolation(err) {
            return 0, ErrEmailTaken
        }
        return 0, fmt.Errorf("failed to insert user: %w", err)
    }

    return id, nil
}

// GetUserByEmail ищет пользователя по email.
// Если пользователя нет — возвращает ErrUserNotFound.
func (r *PostgresRepository) GetUserByEmail(ctx context.Context, email string) (User, error) {
    query := `SELECT id, email, first_name, last_name, password_hash FROM users WHERE email = $1`

    var u User
    err := r.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.PasswordHash)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return User{}, ErrUserNotFound
        }
        return User{}, fmt.Errorf("failed to query user: %w", err)
    }

    return u, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, userID int) (User, error) {
	query := `SELECT id, email, first_name, last_name, password_hash FROM users WHERE id = $1`

	var u User
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("failed to query user: %w", err)
	}

	return u, nil
}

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
